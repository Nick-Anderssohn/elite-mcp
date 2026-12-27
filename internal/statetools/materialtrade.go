package statetools

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// materialTradeName is the tool's name.
const materialTradeName = "material_trade"

// materialTradeDescription is what the model reads to decide when and how to
// call the tool. What the tool works out comes first. It gives the rates in
// one sentence, says that a trader deals in one kind of material and that
// some cannot be traded, that each option pays with one material, how the
// options are ordered, that a plan passed with the call is left what it
// needs, that it reads the journal files and changes nothing, and what
// unloggedGainSentences says of a gain of materials the game does not log,
// and ends
// with one example call.
var materialTradeDescription = "Works out the cheapest trade at a material trader in Elite Dangerous for more units of one material, from the materials the player holds: " +
	"each material that can pay for it, how many units that pays, how many it gets and how many are left after. " +
	"It reads the materials the player holds from the game's own journal files on this PC; it changes nothing and calls no outside service. " +
	unloggedGainSentences +
	"The trader's rates are 6 for 1 a grade up, 1 for 3 a grade down and 6 for 1 between two groups of one kind, multiplied together, " +
	"so two grades up in another group is 216 for 1, and a trade is made in whole batches of that rate. " +
	"A trader deals in one kind of material only, raw, manufactured or encoded, so only a material of the same kind can pay, and some materials cannot be traded at all. " +
	"Each option pays with one material alone, never a mix, and never takes the material wanted over its cap. " +
	"Options that give the whole count come first, the lowest cost first, where the cost counts every unit paid as the grade 1 units it would take to trade up to it within a group; " +
	"between two of one cost, the one that pays fewer units comes first, then by name. " +
	"Options that give only part of the count follow, the one that gives most first. " +
	"At most " + strconv.Itoa(engineering.MaxTradeOptions) + " options are listed, and options_left_out counts the rest. " +
	"An engineering plan passed in plan, in the form engineering_plan takes, is left what it needs: no option spends a material below what the plan needs, and kept_for_plan says how many are kept. " +
	"That plan is for the ship the player flies: this tool takes no ship_id. " +
	"When there is no option, no_trade_reason says why. " +
	envelopeSentences + "\n" +
	`Example: {"material": "Datamined Wake Exceptions", "count": 10}`

// materialTradeInput is the tool's arguments. The entries of plan have the
// schema of engineering_plan's entries: the one planEntryInput, with the same
// limits.
type materialTradeInput struct {
	Material string           `json:"material" jsonschema:"The material wanted, by its English name (Datamined Wake Exceptions) or the game's symbol (dataminedwake), matched loosely."`
	Count    int              `json:"count" jsonschema:"How many more units of it are wanted."`
	Plan     []planEntryInput `json:"plan,omitempty" jsonschema:"An engineering plan for the ship the player flies, its entries as engineering_plan takes them: a fitted_module of it is a module of that ship, and this tool takes no ship_id. No option then spends a material below what the plan needs. Left out, every material held may be spent."`
}

// materialTradeOutput is the tool's answer. When the trade cannot be worked
// out, because the materials held are not known, or a plan names a fitted
// module and the loadout is not known, it has no target and no options, and
// not_known says why. ship is given all the same when the plan names a fitted
// module.
type materialTradeOutput struct {
	Ship             *shortShipOutput    `json:"ship,omitempty" jsonschema:"The ship whose fitted modules the plan names, by type and id: the ship the player flies. Given only when an entry of plan names a fitted_module; absent and listed in not_known when the ship is not known."`
	Target           *tradeTargetOutput  `json:"target,omitempty" jsonschema:"The material wanted, with what the player holds of it. Absent when the trade could not be worked out; not_known then says why."`
	TraderKind       string              `json:"trader_kind,omitempty" jsonschema:"Which kind of material trader deals in it: raw, manufactured or encoded. Absent when no trader deals in it."`
	CountAsked       int                 `json:"count_asked" jsonschema:"The count asked for."`
	CountPlanned     *int                `json:"count_planned,omitempty" jsonschema:"The count the options are worked out for: count_asked, or the room under the cap when that is smaller. Absent with target, and when the target has no cap."`
	Options          []tradeOptionOutput `json:"options,omitempty" jsonschema:"One row for each material that can pay, in order: those that give the whole count first, the lowest cost first; then those that give part of it, the most first. Absent when there is none; no_trade_reason then says why."`
	OptionsLeftOut   *int                `json:"options_left_out,omitempty" jsonschema:"How many more options there are than are listed. Present only when some are left out."`
	RuledOutByPlan   *int                `json:"options_ruled_out_by_plan,omitempty" jsonschema:"How many more materials could pay but for plan: the player holds enough of each for one batch or more, and what the plan needs of it leaves too little. Such a material is in no option and not in options_left_out. Present only above 0."`
	NoTradeReason    string              `json:"no_trade_reason,omitempty" jsonschema:"Why there is no option: cannot_be_traded, no trader deals in the material; grade_in_doubt, the server's table is not sure of its grade, so the rate is not known; at_cap, the player can hold no more of it; nothing_to_pay_with, nothing the player holds, less what a plan needs, pays for one batch that fits under the cap, either because too little of it is free to spend or because each batch it could pay for would take the material over its cap. Present only when options is absent and the reason is known."`
	KeptForPlanNote  string              `json:"kept_for_plan_note,omitempty" jsonschema:"Present when the plan passed is an estimate, as engineering_plan says in estimate: what is kept for the plan is then an estimate too."`
	HoldingsAsOf     string              `json:"holdings_as_of,omitempty" jsonschema:"When the game last wrote the full list of the player's materials, in UTC, RFC 3339. It writes one at every login; held counts that list with every later change applied. Absent with target."`
	ChangesSinceList *int                `json:"changes_since_list,omitempty" jsonschema:"How many journal lines after that list held includes. Absent with target."`
	envelope
}

// tradeTargetOutput is the material wanted.
type tradeTargetOutput struct {
	Name     string `json:"name" jsonschema:"The material's English name."`
	Symbol   string `json:"symbol" jsonschema:"The game's symbol of the material, in lower case."`
	Category string `json:"category" jsonschema:"raw, manufactured or encoded."`
	Grade    int    `json:"grade" jsonschema:"The material's grade, 1 to 5."`
	Held     int    `json:"held" jsonschema:"How many of it the player holds."`
	Cap      *int   `json:"cap,omitempty" jsonschema:"The most of it the player can hold. Absent when its grade is in doubt."`
	Room     *int   `json:"room,omitempty" jsonschema:"How many more of it the player can hold: cap less held, never below 0. Absent with cap."`
}

// tradeOptionOutput is one material paying for the target.
type tradeOptionOutput struct {
	Pay             tradeMaterialOutput `json:"pay" jsonschema:"The material paid with."`
	PayCount        int                 `json:"pay_count" jsonschema:"How many units of it are paid."`
	ReceiveCount    int                 `json:"receive_count" jsonschema:"How many units of the material wanted are received."`
	GivesWholeCount bool                `json:"gives_whole_count" jsonschema:"True when receive_count is at least count_planned."`
	BatchPay        int                 `json:"batch_pay" jsonschema:"The trader's batch: batch_pay units paid give batch_receive units received. A trade is whole batches."`
	BatchReceive    int                 `json:"batch_receive" jsonschema:"The units one batch gives."`
	Held            int                 `json:"held" jsonschema:"How many of the material paid with the player holds."`
	KeptForPlan     *int                `json:"kept_for_plan,omitempty" jsonschema:"How many of it are kept for the plan passed with the call. Present only when that plan needs it."`
	LeftAfter       int                 `json:"left_after" jsonschema:"How many of it the player holds after the trade: held less pay_count, never below kept_for_plan."`
}

// tradeMaterialOutput is the material an option pays with.
type tradeMaterialOutput struct {
	Name   string `json:"name" jsonschema:"The material's English name."`
	Symbol string `json:"symbol" jsonschema:"The game's symbol of the material, in lower case."`
	Grade  int    `json:"grade" jsonschema:"The material's grade, 1 to 5."`
}

// materialTradeDef returns the tool's Def. The largest count is the largest
// cap gamedata gives; the plan's limits are those of every typed plan. The
// tool reads files on this PC only, so it is not open-world.
func materialTradeDef() toolkit.Def {
	least, most := 1.0, float64(gamedata.MaxMaterialCap)
	props := planEntryProps("plan")
	props["count"] = toolkit.Prop{Min: &least, Max: &most}
	return toolkit.Def{
		Name:        materialTradeName,
		Description: materialTradeDescription,
		OpenWorld:   false,
		Props:       props,
	}
}

// addMaterialTrade registers the tool. The material is found, and the plan's
// labels checked, before the tracker is asked. With a plan the tool asks
// EngineeringInputs, as engineering_plan does; with none, Materials, so that
// a question about one material does not walk back for a loadout it has no
// use for.
func addMaterialTrade(s *mcp.Server, t Tracker, e errorTexts) error {
	return toolkit.Add(s, materialTradeDef(), func(ctx context.Context, in materialTradeInput) (materialTradeOutput, error) {
		target, ok, suggestions := gamedata.FindMaterial(in.Material)
		if !ok {
			return materialTradeOutput{}, unknownTradeMaterialError(in.Material, suggestions)
		}
		if err := checkPlanLabels(in.Plan); err != nil {
			return materialTradeOutput{}, err
		}
		q := tradeQuestion{target: target, count: in.Count}
		if len(in.Plan) == 0 {
			v, err := ask(ctx, e, t.Materials, func(v commander.MaterialsView) commander.Meta { return v.Meta })
			if err != nil {
				return materialTradeOutput{}, err
			}
			q.meta, q.materials = v.Meta, v.Materials
			return tradeOut(q), nil
		}

		v, err := ask(ctx, e, t.EngineeringInputs, func(v commander.EngineeringInputsView) commander.Meta { return v.Meta })
		if err != nil {
			return materialTradeOutput{}, err
		}
		q.meta, q.materials = v.Meta, v.Materials
		if namesFittedModule(in.Plan) {
			q.ship, q.missing = shortShipFlown(v.Ship)
		}
		entries, err := resolvePlanEntries(in.Plan, v.Loadout)
		if err != nil {
			var nk *loadoutNotKnownError
			if !errors.As(err, &nk) {
				return materialTradeOutput{}, planErrorText(err, in.Plan)
			}
			// What the plan needs cannot be worked out, so nothing can be
			// promised to be left alone: no option is given.
			q.planNotKnown = true
			q.missing = append(q.missing, loadoutPart.missing(nk.Known))
			return tradeOut(q), nil
		}
		standings, progressKnown := planStandings(v.Engineers)
		if !progressKnown {
			q.missing = append(q.missing, engineerProgressPart.missing(v.Engineers.Known))
		}
		if q.reserved, q.planEstimate, q.gradesMarked, err = engineering.Needs(entries, standings); err != nil {
			return materialTradeOutput{}, planErrorText(err, in.Plan)
		}
		return tradeOut(q), nil
	})
}

// unknownTradeMaterialError is the text the model reads for a material the
// table does not find, with the closest names.
func unknownTradeMaterialError(name string, suggestions []string) error {
	if len(suggestions) == 0 {
		return toolkit.UserError(fmt.Sprintf("No material is named %q. Call materials to see every material the player holds, and name one as its row does.", name))
	}
	return toolkit.UserError(fmt.Sprintf("No material is named %q. The closest names are: %s. "+
		"If one of them is what the user meant, call again with it in material; otherwise call materials to see every material the player holds.",
		name, quoteAll(suggestions)))
}

// tradeQuestion is what one call of the tool works on.
type tradeQuestion struct {
	meta      commander.Meta
	target    gamedata.Material
	count     int
	materials commander.Materials
	// ship is the ship whose fitted modules the plan names; nil when it names
	// none, and when the ship is not known, which missing then lists.
	ship *shortShipOutput
	// reserved is what the plan passed with the call needs, by symbol; nil
	// with no plan.
	reserved map[string]int
	// planEstimate is whether reserved is an estimate, and gradesMarked how
	// many grades of that plan are marked rank_must_rise_first, both as
	// engineering.Needs gives them; false and 0 with no plan, and when the
	// plan's needs could not be worked out.
	planEstimate bool
	gradesMarked int
	// planNotKnown is true when the call carried a plan whose needs could not
	// be worked out.
	planNotKnown bool
	// missing are the parts found not known so far.
	missing []notKnown
}

// tradeOut asks engineering for the trade and maps the result to the
// answer. Only the fields named here reach the model, and every figure is
// engineering's.
//
// When the trade cannot be worked out, the answer has no target and no
// options, and gives no_trade_reason only for a reason that holds whatever
// the player holds: that the material cannot be traded, or that its grade is
// in doubt.
func tradeOut(q tradeQuestion) materialTradeOutput {
	out := materialTradeOutput{Ship: q.ship, CountAsked: q.count}
	if q.target.TraderGroup != "" {
		out.TraderKind = string(q.target.Category)
	}
	shown := []gamedata.Material{q.target}
	held := q.materials.Known == commander.KnownYes
	if !held {
		q.missing = append(q.missing, holdingsPart.missing(q.materials.Known))
	}

	if !held || q.planNotKnown {
		r := engineering.Trade(engineering.TradeRequest{Target: q.target, Count: q.count})
		if r.NoTrade == engineering.NoTradeCannotBeTraded || r.NoTrade == engineering.NoTradeGradeInDoubt {
			out.NoTradeReason = string(r.NoTrade)
		}
	} else {
		r := engineering.Trade(engineering.TradeRequest{
			Target: q.target, Count: q.count, Holdings: holdingCounts(q.materials), Reserved: q.reserved,
		})
		out.Target = &tradeTargetOutput{
			Name: r.Target.Name, Symbol: r.Target.Symbol, Category: string(r.Target.Category), Grade: r.Target.Grade, Held: r.Held,
		}
		if r.HasCap {
			out.Target.Cap, out.Target.Room = ptr(r.Cap), ptr(r.Room)
			out.CountPlanned = ptr(r.CountPlanned)
		}
		for _, o := range r.Options {
			out.Options = append(out.Options, tradeOptionOut(o))
			shown = append(shown, o.Source)
		}
		if r.OptionsLeftOut > 0 {
			out.OptionsLeftOut = ptr(r.OptionsLeftOut)
		}
		out.RuledOutByPlan = aboveZero(r.RuledOutByPlan)
		out.NoTradeReason = string(r.NoTrade)
		out.HoldingsAsOf = timestamp(q.materials.ListedAt)
		out.ChangesSinceList = ptr(q.materials.ChangesSinceList)
	}

	if q.planEstimate {
		out.KeptForPlanNote = keptForPlanNote(q.gradesMarked)
	}

	out.envelope = newEnvelope(q.meta, q.missing)
	out.Warnings = append(out.Warnings, unsureMaterialWarnings(shown)...)
	return out
}

// keptForPlanNote is the note of a trade whose plan is an estimate, marked of
// its grades marked rank_must_rise_first: how the plan is counted, that it can
// need less than is kept, and, when a grade is marked, that it can need more,
// since engineering.Needs leaves out the rolls to make first.
func keptForPlanNote(marked int) string {
	note := "What is kept for the plan is an estimate, counted as engineering_plan counts it: " +
		"the player's rank with an engineer rises along the plan, and starts at 1 where the server knows no rank. " +
		"The plan can need less than is kept."
	if marked > 0 {
		note += " It can also need more: engineering_plan marks " + plural(marked, "grade", "grades") +
			" of it rank_must_rise_first, and says there what to do first."
	}
	return note
}

// tradeOptionOut maps one option to its row. kept_for_plan is given only
// when the plan keeps some of the source.
func tradeOptionOut(o engineering.TradeOption) tradeOptionOutput {
	row := tradeOptionOutput{
		Pay:      tradeMaterialOutput{Name: o.Source.Name, Symbol: o.Source.Symbol, Grade: o.Source.Grade},
		PayCount: o.Pay, ReceiveCount: o.Receive, GivesWholeCount: o.GivesWholeCount,
		BatchPay: o.BatchPay, BatchReceive: o.BatchReceive,
		Held: o.Held, LeftAfter: o.LeftAfter,
	}
	if o.Kept > 0 {
		row.KeptForPlan = ptr(o.Kept)
	}
	return row
}

// unsureMaterialWarnings words, once each and in order, every material shown
// whose row the table marks as in doubt, with the table's reason, as every
// other answer words it.
func unsureMaterialWarnings(shown []gamedata.Material) []string {
	var out []string
	var seen []string
	for _, m := range shown {
		if m.Unsure == "" || slices.Contains(seen, m.Symbol) {
			continue
		}
		seen = append(seen, m.Symbol)
		out = append(out, warningText(commander.Warning{Kind: commander.WarnMaterialUnsure, Symbol: m.Symbol, Reason: m.Unsure}))
	}
	return out
}
