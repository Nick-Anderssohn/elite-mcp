package statetools

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// shipLoadoutName is the tool's name.
const shipLoadoutName = "ship_loadout"

// shipLoadoutDescription is what the model reads to decide when and how to
// call the tool. What the tool does comes first. It says exactly what the
// jump range and the two power draw figures are, when the game writes the
// draw and what draw_is_stale means, which names leave the PC, and ends with
// one example call. With ship_id it reports a stored ship, which gets no
// draw.
var shipLoadoutDescription = "Reports what is fitted to the ship the player flies in Elite Dangerous, or to the stored ship of ship_id: " +
	"each module by its English name, class and rating, with the game's code beside it, and its engineering: " +
	"the engineer, the blueprint, the grade and how far through it the module is, and the experimental effect; " +
	"the ship's jump range, masses and capacities; and the power its modules draw against what its power plant gives. " +
	"It reads the game's own journal files on this PC and changes nothing; it calls no outside service. " +
	"The answer holds the ship's name and ident, and these leave the PC with the answer. " +
	"A ship the player has not named has no name in the answer. " +
	"The game writes no loadout after an engineering roll, and none while the outfitting screen stays open, " +
	"so the server keeps the loadout itself: the game's last loadout, with every roll, purchase, sale, swap, store and retrieval since applied. " +
	"What such a change does not say is listed in not_known, never guessed. " +
	"blueprint is the journal's own name for a blueprint, such as FSD_LongRange; blueprint_name is its English name on that kind of module, " +
	"such as Increased FSD Range, from a table bundled with the server, and is absent, with a warning, for a blueprint the table does not know. " +
	"max_jump_range_ly is the game's own MAX figure: the range with no cargo and fuel for one jump only. No laden range is worked out. " +
	"When modules_changed_at is present, a module changed after the game last wrote the loadout, " +
	"so the jump range, masses and capacities are the game's figures from before that change. " +
	"power.draw_mw is the sum of the figures in the game's ModulesInfo.json, which lists the modules of the right-hand modules panel, not all with a figure, " +
	"and does not say which modules are switched on; power.draw_retracted_mw is the same sum without the weapon hardpoints. " +
	"The power draw is the figure the game last wrote, which it does when the right-hand modules panel is opened and a figure has changed. " +
	"draw_is_stale means a module changed, or the player left the ship for another and came back, after that, so the figure may be out of date: " +
	"the server reads the journals back to the time the file was written to tell. " +
	"draw_is_stale is also true when the journals do not show the ship at that time, because a change cannot then be ruled out. " +
	"When the journals show the file was written while the player's ship was another, " +
	"or it is not stale and does not list this ship's power plant and so was last written in another vessel, such as the SRV, " +
	"the draw is left out and named in not_known. " +
	"A stored ship gets no draw. " +
	"Opening the panel aboard the ship makes the game write a new one if a figure changed. " +
	"power.capacity_mw is the power plant's engineered figure when it has one, and otherwise the stock figure for its code; capacity_source says which. " +
	"Name up to " + strconv.Itoa(commander.MaxDetailedModules) + " modules in modules, each by its slot, kind or full name, to list only those, with their modified values: " +
	"a kind's name, such as frame shift drive, finds every module of that kind, whatever its model, a plain drive and one with supercruise overcharge alike; " +
	"a full name, such as Bi-Weave Shield Generator, that model alone; a word several kinds share, such as limpet controller, the modules of all of them. " +
	"With modules, the jump range, masses, capacities and power come as without it. " +
	"engineering keeps only the engineered modules, or only those not engineered. Cosmetic slots are not listed; cosmetic_slots_left_out counts them. " +
	envelopeSentences + "\n" +
	`Example: {"modules": ["frame shift drive"]}`

// The values of engineering.
const (
	engineeringAny           = "any"
	engineeringEngineered    = "engineered"
	engineeringNotEngineered = "not_engineered"
)

// engineeringFilters are the values engineering accepts, in the order the
// schema lists them.
var engineeringFilters = []string{engineeringAny, engineeringEngineered, engineeringNotEngineered}

// shipLoadoutInput is the tool's arguments. ShipID is nil when ship_id is
// left out or null; 0 is a ship's id.
type shipLoadoutInput struct {
	ShipID      *uint64  `json:"ship_id,omitempty" jsonschema:"The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to report that ship in place of the ship the player flies. For a ship in storage the answer is its loadout as the game last wrote it, with every change the journal logged while it was flown since, read from the journal files inside the server's look-back, or listed in not_known when they hold none: loadout_as_of says when the game wrote it, ship_in_storage is true, and no power draw is given, because the game keeps one power file, ModulesInfo.json, written for the ship the player is aboard. The id of the ship flown gives the same answer as leaving ship_id out. An id that is not one of the player's ships, such as that of a ship that was sold, is refused, and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id."`
	Modules     []string `json:"modules,omitempty" jsonschema:"Modules to list in full, with their modified values, each by its slot (FrameShiftDrive), its kind (frame shift drive) or its full name (Bi-Weave Shield Generator), matched loosely. A kind's name finds every module of that kind, whatever its model: a plain frame shift drive and one with supercruise overcharge alike. A full name finds that model alone. A word several kinds share (limpet controller) finds the modules of all of them. Left out, every module is listed without modified values."`
	Engineering string   `json:"engineering,omitempty" jsonschema:"Which modules to list: any; engineered, only those with a blueprint; or not_engineered, only those known to have none."`
}

// shipLoadoutOutput is the tool's answer. A part that is not known is left
// out and listed in not_known.
type shipLoadoutOutput struct {
	Ship                 *shipOutput     `json:"ship,omitempty" jsonschema:"The ship the answer is of: the ship the player flies, which stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter; or, with ship_id, the ship of that id."`
	ShipInStorage        *bool           `json:"ship_in_storage,omitempty" jsonschema:"Present, and true, only when the answer is of a ship in storage, named by ship_id. Its loadout, when known, is as old as loadout_as_of and modules_changed_at say, and power gives no draw."`
	LoadoutAsOf          string          `json:"loadout_as_of,omitempty" jsonschema:"When the game last wrote this ship's loadout, in UTC, RFC 3339. It writes the next one when the player leaves outfitting, boards the ship or logs in aboard it."`
	ModulesChangedAt     string          `json:"modules_changed_at,omitempty" jsonschema:"When a module last changed after loadout_as_of, in UTC, RFC 3339. Present only then: the jump range, masses, capacities and rebuy cost are then older than the modules listed."`
	MaxJumpRangeLY       *float64        `json:"max_jump_range_ly,omitempty" jsonschema:"The game's MAX jump range, in light years: with no cargo and fuel for one jump only. As the game wrote it with the loadout."`
	UnladenMassT         *float64        `json:"unladen_mass_t,omitempty" jsonschema:"The ship's mass with no cargo and no fuel, in tonnes, as the game wrote it with the loadout."`
	CargoCapacityT       *int            `json:"cargo_capacity_t,omitempty" jsonschema:"The ship's cargo capacity, in tonnes, as the game wrote it with the loadout."`
	FuelCapacityT        *float64        `json:"fuel_capacity_t,omitempty" jsonschema:"The capacity of the ship's main fuel tank, in tonnes, as the game wrote it with the loadout."`
	FuelReserveT         *float64        `json:"fuel_reserve_t,omitempty" jsonschema:"The capacity of the ship's reserve fuel tank, in tonnes, as the game wrote it with the loadout."`
	RebuyCostCR          *int64          `json:"rebuy_cost_cr,omitempty" jsonschema:"The ship's rebuy cost in credits, as the game wrote it with the loadout at loadout_as_of. The server works out no rebuy cost: a module that changed after loadout_as_of, which modules_changed_at then marks, is not in it. A 0 is the game's own figure, passed on as written; rebuy_cost_note then says what is known of it."`
	RebuyCostNote        string          `json:"rebuy_cost_note,omitempty" jsonschema:"Present only when rebuy_cost_cr is 0: what is known of a 0 the game writes, and what makes it write the next loadout."`
	Power                *powerOutput    `json:"power,omitempty" jsonschema:"What the ship's modules draw and what its power plant gives. Absent when neither is known."`
	Modules              *[]moduleOutput `json:"modules,omitempty" jsonschema:"The modules listed, one row each, in the order of the game's loadout. Empty when none passes the filter. Absent when the loadout is not known."`
	AmmunitionNote       string          `json:"ammunition_note,omitempty" jsonschema:"Present when a module listed has ammo_in_clip or ammo_in_hopper: how old those figures are, and what makes the game write the next loadout."`
	CosmeticSlotsLeftOut *int            `json:"cosmetic_slots_left_out,omitempty" jsonschema:"How many cosmetic slots, such as paint jobs, decals and bobbleheads, the loadout holds and the answer does not list."`
	envelope
}

// powerOutput is the ship's power.
type powerOutput struct {
	CapacityMW      *float64 `json:"capacity_mw,omitempty" jsonschema:"What the power plant gives, in megawatts."`
	CapacitySource  string   `json:"capacity_source,omitempty" jsonschema:"Where capacity_mw comes from: engineering, the power plant's own engineered figure; or table, the stock figure for its code."`
	DrawMW          *float64 `json:"draw_mw,omitempty" jsonschema:"The sum of the figures in the game's ModulesInfo.json, in megawatts. The file lists the modules of the right-hand modules panel and gives no figure for some of them, as it has been seen to give none for hull and module reinforcement packages: such a module adds nothing to the sum. The file does not say which modules are switched on."`
	DrawRetractedMW *float64 `json:"draw_retracted_mw,omitempty" jsonschema:"draw_mw without the weapon hardpoints, in megawatts."`
	DrawAsOf        string   `json:"draw_as_of,omitempty" jsonschema:"When the game wrote ModulesInfo.json, in UTC, RFC 3339. It writes it when the right-hand modules panel is opened and a figure has changed."`
	DrawIsStale     *bool    `json:"draw_is_stale,omitempty" jsonschema:"True when a module changed, or the player left the ship for another and came back, after draw_as_of, so the draw may be out of date: the server reads the journals back to draw_as_of to tell. Also true when the journals it can read do not show the player's ship at draw_as_of, because a change cannot then be ruled out, nor that the file was written while the player's ship was another. Opening the right-hand modules panel aboard the ship makes the game write it again if a figure changed."`
}

// moduleOutput is one module fitted.
type moduleOutput struct {
	Slot                   string           `json:"slot" jsonschema:"The slot, as the game names it, such as FrameShiftDrive or Slot03_Size4."`
	SlotKind               string           `json:"slot_kind" jsonschema:"The kind of slot: hardpoint, utility, core_internal, optional_internal, or other for a slot the server does not know."`
	Name                   string           `json:"name,omitempty" jsonschema:"The module's English name. Absent when the server's tables do not know its code, which is then the only name it has."`
	Class                  *int             `json:"class,omitempty" jsonschema:"The module's class: the number of its size, such as 5 for a size 5 frame shift drive; 1 to 4 for a small to huge weapon, and 0 for a utility. Absent when its code does not tell it."`
	Rating                 string           `json:"rating,omitempty" jsonschema:"The module's rating letter. Absent when its code does not tell it, as for most weapons."`
	Mount                  string           `json:"mount,omitempty" jsonschema:"How a weapon is mounted: fixed, gimballed or turreted. Absent for a module that has no mount."`
	Code                   string           `json:"code" jsonschema:"The game's code of the module, in lower case."`
	On                     *bool            `json:"on,omitempty" jsonschema:"Whether the module is switched on, as the game wrote it with the loadout."`
	Priority               *int             `json:"priority,omitempty" jsonschema:"The module's power priority, as the journal gives it, counted from 0."`
	AmmoInClip             *int             `json:"ammo_in_clip,omitempty" jsonschema:"The ammunition in the module's clip, as the game wrote it with the loadout at loadout_as_of, not the count now: the game writes no loadout when ammunition is used or bought. Absent for a module the loadout gave none for, as for one that takes no ammunition, and for a module that entered its slot after loadout_as_of, which not_known then lists unless it is a passenger cabin."`
	AmmoInHopper           *int             `json:"ammo_in_hopper,omitempty" jsonschema:"The ammunition in the module's hopper, as the game wrote it with the loadout at loadout_as_of, not the count now. Absent as ammo_in_clip is."`
	PowerMW                *float64         `json:"power_mw,omitempty" jsonschema:"What the module draws, in megawatts, from the game's ModulesInfo.json. Absent when the answer gives no power.draw_mw, when the file does not list this module in this slot, and when it lists it with no figure."`
	Engineer               string           `json:"engineer,omitempty" jsonschema:"The engineer who last worked on the module. Absent when it has no engineering."`
	Blueprint              string           `json:"blueprint,omitempty" jsonschema:"The blueprint on the module, by the journal's own name, such as FSD_LongRange. Absent when it has no engineering."`
	BlueprintName          string           `json:"blueprint_name,omitempty" jsonschema:"The blueprint's English name on this kind of module, such as Increased FSD Range, from the server's blueprints table. Absent when it has no engineering, and when the table does not know the blueprint; a warning then says so."`
	Grade                  *int             `json:"grade,omitempty" jsonschema:"The blueprint's grade, 1 to 5."`
	GradeProgressPercent   *float64         `json:"grade_progress_percent,omitempty" jsonschema:"How far through its grade the module is, 0 to 100."`
	ExperimentalEffect     string           `json:"experimental_effect,omitempty" jsonschema:"The experimental effect on the module, by the name the journal gives it."`
	ExperimentalEffectCode string           `json:"experimental_effect_code,omitempty" jsonschema:"The game's code of the experimental effect."`
	ModifiedValues         *[]modifiedValue `json:"modified_values,omitempty" jsonschema:"The values the engineering changes, for a module named in modules; empty for one with no engineering. Absent for every other module."`
}

// modifiedValue is one value engineering changes.
type modifiedValue struct {
	Label         string   `json:"label" jsonschema:"What is changed, as the game names it, such as Mass or FSDOptimalMass."`
	Value         *float64 `json:"value,omitempty" jsonschema:"The value with the engineering."`
	OriginalValue *float64 `json:"original_value,omitempty" jsonschema:"The module's value without engineering."`
	LessIsGood    *bool    `json:"less_is_good,omitempty" jsonschema:"True when a lower value is better."`
	ValueText     string   `json:"value_text,omitempty" jsonschema:"The value as text, where the game gives it as text and not as a number."`
}

// The parts of ship_loadout that can be not known, and how each is worded.
var (
	loadoutPart = part{
		name:       "loadout",
		how:        loadoutHow,
		notWritten: "The game has not written this ship's loadout since the player switched to it or logged in.",
	}
	capacityPart = part{name: "power.capacity_mw", how: loadoutHow}
	drawPart     = part{
		name:       "power.draw_mw",
		how:        "Open the right-hand modules panel aboard the ship, not in the SRV: the game writes ModulesInfo.json when the panel is opened and a figure has changed.",
		notWritten: "The game has not written ModulesInfo.json, or the file could not be used; the warnings say why when there is a reason.",
	}
)

// loadoutHow is what makes the game write the ship's loadout again. It names
// no one value, so that it reads right in not_known for any part the loadout
// gives and at the end of the warning that the figures are older than the
// modules.
const loadoutHow = "The game writes the ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it."

// rebuyCostNote is rebuy_cost_note: what is known of a rebuy cost of 0 the
// game wrote with the loadout, and what makes it write the next one. The
// game has been seen to write 0 with the first loadout of a ship and a cost
// above 0 with the next, so the answer passes a 0 on as written and never
// calls it no rebuy cost.
const rebuyCostNote = "The game wrote a rebuy cost of 0 with this ship's last loadout. " + rebuyZeroSeen + loadoutHow

// rebuyZeroSeen is what has been seen of a rebuy cost of 0, the one source
// of the sentence for ship_loadout's and stored_ships' notes.
const rebuyZeroSeen = "It has been seen to write 0 with the first loadout of a ship and a cost above 0 with the next, " +
	"so a 0 is not known to be what a rebuy would cost. "

// ammunitionNote is ammunition_note: the ammunition of the modules listed is
// as old as the loadout, since the game writes no loadout when ammunition is
// used or bought, and what makes it write the next one. It says nothing of
// what a clip or a hopper holds beyond the two words, gives no sum of them,
// and calls no module a weapon: utility mounts carry the figures too.
const ammunitionNote = "ammo_in_clip and ammo_in_hopper are what the game wrote with this ship's loadout, at loadout_as_of, not the counts now: " +
	"the game writes no loadout when ammunition is used or bought. " + loadoutHow

// shipLoadoutDef returns the tool's Def. The most modules one call may name
// comes from commander. The tool reads files on this PC only, so it is not
// open-world.
func shipLoadoutDef() toolkit.Def {
	maxModules := commander.MaxDetailedModules
	return toolkit.Def{
		Name:        shipLoadoutName,
		Description: shipLoadoutDescription,
		OpenWorld:   false,
		Props: map[string]toolkit.Prop{
			"modules":     {MaxItems: &maxModules},
			"engineering": {Enum: engineeringFilters, Default: engineeringAny},
			"ship_id":     shipIDProp(),
		},
	}
}

func addShipLoadout(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, shipLoadoutDef(), func(ctx context.Context, in shipLoadoutInput) (shipLoadoutOutput, error) {
		question := t.Loadout
		if in.ShipID != nil {
			id := commander.ShipID(*in.ShipID)
			question = func(ctx context.Context) (commander.LoadoutView, error) { return t.LoadoutOfShip(ctx, id) }
		}
		v, err := ask(ctx, e, question, func(v commander.LoadoutView) commander.Meta { return v.Meta })
		if err != nil {
			return shipLoadoutOutput{}, err
		}
		if err := refuseShip(in.ShipID, v.Whose); err != nil {
			return shipLoadoutOutput{}, err
		}
		return loadoutOutput(v, in)
	})
}

// loadoutOutput maps a view to the answer, field by field, keeping the
// modules the arguments ask for. Only the fields named here reach the model.
// It is the one mapping of a view, whatever ship it is of: a ship in storage
// adds ship_in_storage and words a name or ident not given as of a ship in
// storage, and commander gives it no draw and no module's figure.
func loadoutOutput(v commander.LoadoutView, in shipLoadoutInput) (shipLoadoutOutput, error) {
	var out shipLoadoutOutput
	var missing []notKnown
	unknownBlueprints := 0

	if sh := v.Ship; sh.Known == commander.KnownYes {
		ship, gaps := shipOutOf("ship", sh, v.Whose)
		out.Ship = &ship
		missing = append(missing, gaps...)
	} else {
		missing = append(missing, shipPart.missing(sh.Known))
	}
	out.ShipInStorage = inStorage(v.Whose)

	if l := v.Loadout; l.Known == commander.KnownYes {
		gaps, unknown, err := loadoutOut(&out, l, in)
		if err != nil {
			return shipLoadoutOutput{}, err
		}
		missing = append(missing, gaps...)
		unknownBlueprints = unknown
	} else {
		missing = append(missing, loadoutPart.missing(l.Known))
	}

	power, gaps := powerOut(v.Power)
	out.Power = power
	missing = append(missing, gaps...)

	meta := v.Meta
	if unknownBlueprints > 0 {
		meta.Warnings = append(slices.Clone(meta.Warnings), commander.Warning{Kind: commander.WarnBlueprintNotInTable, Count: unknownBlueprints})
	}
	out.envelope = newEnvelope(meta, missing)
	return out, nil
}

// loadoutOut fills the parts of the answer a known loadout gives: its time,
// its figures and the modules the arguments ask for. It returns the parts it
// found not known and how many of the modules listed have a blueprint the
// table does not know, or the error the model reads when the modules named
// cannot be listed.
func loadoutOut(out *shipLoadoutOutput, l commander.Loadout, in shipLoadoutInput) ([]notKnown, int, error) {
	var missing []notKnown
	out.LoadoutAsOf = timestamp(l.AsOf)
	if !l.ModulesChangedAt.IsZero() {
		out.ModulesChangedAt = timestamp(l.ModulesChangedAt)
	}
	figures := []struct {
		name string
		v    commander.Opt[float64]
		dst  **float64
	}{
		{"max_jump_range_ly", l.Figures.MaxJumpRange, &out.MaxJumpRangeLY},
		{"unladen_mass_t", l.Figures.UnladenMass, &out.UnladenMassT},
		{"fuel_capacity_t", l.Figures.FuelMain, &out.FuelCapacityT},
		{"fuel_reserve_t", l.Figures.FuelReserve, &out.FuelReserveT},
	}
	for _, f := range figures {
		if f.v.Given {
			*f.dst = ptr(f.v.Value)
		} else {
			missing = append(missing, notGiven(f.name))
		}
	}
	if c := l.Figures.CargoCapacity; c.Given {
		out.CargoCapacityT = ptr(c.Value)
	} else {
		missing = append(missing, notGiven("cargo_capacity_t"))
	}
	if r := l.Figures.Rebuy; r.Given {
		out.RebuyCostCR = ptr(r.Value)
		if r.Value == 0 {
			out.RebuyCostNote = rebuyCostNote
		}
	} else {
		missing = append(missing, notGiven("rebuy_cost_cr"))
	}

	var fitted []commander.Fitted
	cosmetic := 0
	for _, f := range l.Modules {
		if f.SlotKind == gamedata.SlotCosmetic {
			cosmetic++
			continue
		}
		fitted = append(fitted, f)
	}
	out.CosmeticSlotsLeftOut = ptr(cosmetic)

	detailed := len(in.Modules) > 0
	listed := make([]int, len(fitted))
	for i := range fitted {
		listed[i] = i
	}
	if detailed {
		found, err := findAllFitted(fitted, in.Modules)
		if err != nil {
			return nil, 0, findError(err)
		}
		if len(found) > commander.MaxDetailedModules {
			return nil, 0, tooManyModulesError(fitted, found)
		}
		listed = found
	}

	rows := make([]moduleOutput, 0, len(listed))
	var gaps moduleGaps
	unknownBlueprints := 0
	for _, i := range listed {
		f := fitted[i]
		if !passes(f.Engineering, in.Engineering) {
			gaps.filteredOut(f)
			continue
		}
		row := moduleOut(f, detailed)
		if row.Blueprint != "" && row.BlueprintName == "" {
			unknownBlueprints++
		}
		rows = append(rows, row)
		gaps.note(f, detailed)
		if row.AmmoInClip != nil || row.AmmoInHopper != nil {
			out.AmmunitionNote = ammunitionNote
		}
	}
	out.Modules = &rows
	return append(missing, gaps.missing()...), unknownBlueprints, nil
}

// notGiven words a figure the game's loadout line for the ship did not
// give.
func notGiven(name string) notKnown {
	return notKnown{Part: name, Why: "The game's last loadout line for this ship does not give it.", HowToGetIt: loadoutHow}
}

// passes says whether a module of that engineering is listed under the
// filter. A module whose engineering is not known passes only no filter:
// whether it is engineered is not known.
func passes(e commander.FittedEngineering, filter string) bool {
	switch filter {
	case engineeringEngineered:
		return e.Engineered()
	case engineeringNotEngineered:
		return e.Known == commander.KnownYes && !e.Engineered()
	}
	return true
}

// moduleOut maps one module to its row. Its modified values are given when
// detailed and known.
func moduleOut(f commander.Fitted, detailed bool) moduleOutput {
	row := moduleOutput{Slot: f.Slot, SlotKind: string(f.SlotKind), Code: f.Code}
	row.Name, row.Class, row.Rating, row.Mount = moduleNames(f.Module, f.InTable)
	if f.OnKnown == commander.KnownYes {
		if f.On.Given {
			row.On = ptr(f.On.Value)
		}
		if f.Priority.Given {
			row.Priority = ptr(f.Priority.Value)
		}
		// commander holds no ammunition for a passenger cabin, nor for a
		// module whose on and priority are not known.
		if f.AmmoInClip.Given {
			row.AmmoInClip = ptr(f.AmmoInClip.Value)
		}
		if f.AmmoInHopper.Given {
			row.AmmoInHopper = ptr(f.AmmoInHopper.Value)
		}
	}
	if f.PowerMW.Given {
		row.PowerMW = ptr(f.PowerMW.Value)
	}
	e := f.Engineering
	if e.Known != commander.KnownYes {
		return row
	}
	if e.Engineered() {
		b := blueprintOut(e, f.Module, f.InTable)
		row.Blueprint, row.BlueprintName, row.Grade, row.GradeProgressPercent = b.blueprint, b.name, b.grade, b.progressPercent
		if e.Engineer.Given {
			row.Engineer = e.Engineer.Value
		}
	}
	if e.EffectKnown == commander.KnownYes && e.Effect.Given && e.Effect.Value != "" {
		row.ExperimentalEffectCode = e.Effect.Value
		if e.EffectName.Given {
			row.ExperimentalEffect = e.EffectName.Value
		}
	}
	if detailed && e.ValuesKnown == commander.KnownYes {
		values := make([]modifiedValue, len(e.Values))
		for i, m := range e.Values {
			mv := modifiedValue{Label: m.Label}
			if m.Value.Given {
				mv.Value = ptr(m.Value.Value)
			}
			if m.OriginalValue.Given {
				mv.OriginalValue = ptr(m.OriginalValue.Value)
			}
			if m.LessIsGood.Given {
				mv.LessIsGood = ptr(m.LessIsGood.Value)
			}
			mv.ValueText = nameOrCode(m.ValueStrText, m.ValueStr.Value) // the display text first
			values[i] = mv
		}
		row.ModifiedValues = &values
	}
	return row
}

// moduleNames is what the tables say a module is, as a row shows it: its
// English name, class, rating and mount. Each is empty, and the class nil,
// when no table holds the module's code (inTable false), or when its code
// does not tell it.
func moduleNames(m gamedata.Module, inTable bool) (name string, class *int, rating, mount string) {
	if !inTable {
		return "", nil, "", ""
	}
	if m.HasClass {
		class = ptr(m.Class)
	}
	return m.Name, class, m.Rating, string(m.Mount)
}

// blueprintRow is the blueprint of an engineered module as a row shows it.
type blueprintRow struct {
	blueprint, name string
	grade           *int
	progressPercent *float64
}

// blueprintOut returns the blueprint of an engineered module, of what the
// tables say of it (m, and inTable false when no table holds its code): the
// journal's name, the blueprints table's English name, the grade and the
// progress through it, each when known.
func blueprintOut(e commander.FittedEngineering, m gamedata.Module, inTable bool) blueprintRow {
	out := blueprintRow{blueprint: e.Blueprint.Value}
	out.name, _ = blueprintName(e, m, inTable)
	if e.Grade.Given {
		out.grade = ptr(e.Grade.Value)
	}
	if e.Progress.Given {
		out.progressPercent = ptr(round2(e.Progress.Value * 100))
	}
	return out
}

// blueprintName is the English name of an engineered module's blueprint,
// from the blueprints table, which finds it by the journal's id and, when
// the id is not in the table, by the journal's name. The name is the one on
// the module's own group when the table knows the module (inTable) and the
// blueprint fits its group, as a blueprint found by name alone otherwise has
// its family's name. ok is false when the table finds the blueprint by
// neither.
func blueprintName(e commander.FittedEngineering, m gamedata.Module, inTable bool) (name string, ok bool) {
	var id gamedata.BlueprintID
	if e.BlueprintID.Given {
		id = e.BlueprintID.Value
	}
	b, ok := gamedata.BlueprintByJournal(id, e.Blueprint.Value)
	if !ok {
		return "", false
	}
	if inTable && slices.Contains(b.Groups, m.Group) {
		for _, onGroup := range gamedata.BlueprintsFor(m.Group) {
			if onGroup.Key == b.Key {
				return onGroup.Name, true
			}
		}
	}
	return b.Name, true
}

// moduleGaps collects, for the modules listed, the slots of each part a
// change since the game's last loadout line leaves not known. Each part is
// one entry of not_known, which names the slots.
type moduleGaps struct {
	onAndPriority, ammunition, engineering, effect, values []string
}

// note adds a module listed. The ammunition of a module is not known when
// its on and priority are not, but for a passenger cabin, of which no
// ammunition is ever held: commander.TakesNoAmmunition is the one place of
// that rule.
func (g *moduleGaps) note(f commander.Fitted, detailed bool) {
	if f.OnKnown != commander.KnownYes {
		g.onAndPriority = append(g.onAndPriority, f.Slot)
		if !commander.TakesNoAmmunition(f.Code) {
			g.ammunition = append(g.ammunition, f.Slot)
		}
	}
	e := f.Engineering
	if e.Known != commander.KnownYes {
		g.engineering = append(g.engineering, f.Slot)
		return
	}
	if e.EffectKnown != commander.KnownYes {
		g.effect = append(g.effect, f.Slot)
	}
	if detailed && e.ValuesKnown != commander.KnownYes {
		g.values = append(g.values, f.Slot)
	}
}

// filteredOut adds a module the engineering filter leaves out. One whose
// engineering is not known is left out by either filter, so not_known names
// it: the list is not complete without it.
func (g *moduleGaps) filteredOut(f commander.Fitted) {
	if f.Engineering.Known != commander.KnownYes {
		g.engineering = append(g.engineering, f.Slot)
	}
}

// missing words the gaps, one entry for each part, in a fixed order.
func (g moduleGaps) missing() []notKnown {
	var out []notKnown
	add := func(part string, slots []string, why string) {
		if len(slots) > 0 {
			out = append(out, notKnown{Part: part, Why: "Not known for " + slotList(slots) + ": " + why, HowToGetIt: loadoutHow})
		}
	}
	entered := "each entered its slot after the game last wrote this ship's loadout, and the line that put it there does not say."
	add("modules[].on", g.onAndPriority, entered)
	add("modules[].priority", g.onAndPriority, entered)
	add("modules[].ammo_in_clip", g.ammunition, entered)
	add("modules[].ammo_in_hopper", g.ammunition, entered)
	add("modules[].engineering", g.engineering,
		"each was bought after the game last wrote this ship's loadout, and a module can be sold already engineered. "+
			"Its engineer, blueprint, grade, experimental effect and modified values are left out, and a filter on engineering leaves it out.")
	retrieved := "each was taken out of storage after the game last wrote this ship's loadout, and the line that retrieved it does not say."
	add("modules[].experimental_effect", g.effect, retrieved)
	add("modules[].modified_values", g.values, retrieved)
	return out
}

// slotList names slots for a sentence: "the module in A", or "the modules
// in A, B and C".
func slotList(slots []string) string {
	if len(slots) == 1 {
		return "the module in " + slots[0]
	}
	return "the modules in " + strings.Join(slots[:len(slots)-1], ", ") + " and " + slots[len(slots)-1]
}

// capacitySources are the values of capacity_source, by where commander
// took the capacity from.
var capacitySources = map[commander.CapacitySource]string{
	commander.CapacityFromEngineering: "engineering",
	commander.CapacityFromTable:       "table",
}

// powerOut maps the ship's power to its part of the answer, and lists the
// parts of it that are not known. It is nil when neither the capacity nor
// the draw is known.
func powerOut(p commander.Power) (*powerOutput, []notKnown) {
	var out powerOutput
	var missing []notKnown
	known := false
	if p.Capacity == commander.KnownYes {
		known = true
		out.CapacityMW = ptr(p.CapacityMW)
		out.CapacitySource = capacitySources[p.CapacitySource]
	} else {
		missing = append(missing, capacityPart.missing(p.Capacity))
	}
	if p.Draw == commander.KnownYes {
		known = true
		out.DrawMW = ptr(round2(p.DrawMW))
		out.DrawRetractedMW = ptr(round2(p.DrawRetractedMW))
		out.DrawAsOf = timestamp(p.DrawAsOf)
		out.DrawIsStale = ptr(p.DrawIsStale)
	} else {
		missing = append(missing, drawPart.missing(p.Draw))
	}
	if !known {
		return nil, missing
	}
	return &out, missing
}

// findError turns an error of findAllFitted into the text the model reads.
func findError(err error) error {
	var none *noSuchModuleError
	var notFitted *notFittedError
	switch {
	case errors.As(err, &none):
		if len(none.suggestions) == 0 {
			return toolkit.UserError(fmt.Sprintf("No slot, module or kind of module is named %q. "+
				"Call again without modules to see every module fitted, and name one as its row does.", none.word))
		}
		quoted := make([]string, len(none.suggestions))
		for i, s := range none.suggestions {
			quoted[i] = fmt.Sprintf("%q", s)
		}
		return toolkit.UserError(fmt.Sprintf("No slot, module or kind of module is named %q. The closest names are: %s. "+
			"If one of them is what the user meant, call again with it in modules; otherwise call without modules to see every module fitted.",
			none.word, strings.Join(quoted, ", ")))
	case errors.As(err, &notFitted):
		return toolkit.UserError(fmt.Sprintf("No module fitted to the ship is %q. "+
			"Call again without modules to see every module fitted.", notFitted.word))
	}
	return err
}

// tooManyModulesError is the text the model reads when the names in modules
// find more modules than one call may list in full: it names their slots,
// so the model can name fewer.
func tooManyModulesError(fitted []commander.Fitted, found []int) error {
	slots := make([]string, len(found))
	for i, k := range found {
		slots[i] = fitted[k].Slot
	}
	return toolkit.UserError(fmt.Sprintf("The names in modules find %d modules, and one call lists at most %d in full. "+
		"They are in the slots %s. Call again with fewer of them, each by its slot.",
		len(found), commander.MaxDetailedModules, strings.Join(slots, ", ")))
}
