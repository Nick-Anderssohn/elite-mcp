package statetools_test

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The name of the tool, as a client calls it.
const materialTrade = "material_trade"

// tradeHoldings are the materials of TR1's folder, with made-up counts: 60
// Eccentric Hyperspace Trajectories, the grade 4 of the group Datamined Wake
// Exceptions is the grade 5 of; 30 Adaptive Encryptors Capture, a grade 5
// encoded material of another group; 12 Atypical Disrupted Wake Echoes, the
// grade 1 of the target's group; and 100 Iron, a raw material.
func tradeHoldings() []commander.MaterialHolding {
	return []commander.MaterialHolding{
		holding("iron", 100), holding("disruptedwakeechoes", 12), holding("hyperspacetrajectories", 60), holding("adaptiveencryptors", 30),
	}
}

// tradeView is a view of the player's materials holding held.
func tradeView(held ...commander.MaterialHolding) commander.MaterialsView {
	return commander.MaterialsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 20, FilesWalked: 1}},
		Materials: commander.Materials{
			Known: commander.KnownYes, ListedAt: materialsListedAt, ChangesSinceList: 3, Held: held,
		},
	}
}

// tradeInputsView is planInputsView holding the materials of tradeHoldings.
func tradeInputsView() commander.EngineeringInputsView {
	v := planInputsView()
	v.Materials.Held = tradeHoldings()
	return v
}

// tr1Args is TR1's call: 10 Datamined Wake Exceptions.
func tr1Args() map[string]any {
	return map[string]any{"material": "Datamined Wake Exceptions", "count": 10}
}

// rangeEntry is a plan entry that needs 4 Eccentric Hyperspace Trajectories at
// rank 5: Increased Range to grade 4 on a frame shift drive not fitted.
func rangeEntry() map[string]any {
	return map[string]any{"blueprint": "Increased Range", "target_grade": 4, "module_kind": "frame shift drive"}
}

// withPlan returns args with plan as its plan.
func withPlan(args map[string]any, plan ...any) map[string]any {
	out := maps.Clone(args)
	out["plan"] = plan
	return out
}

// mustMaterial returns the materials table's row of a symbol.
func mustMaterial(t *testing.T, symbol string) gamedata.Material {
	t.Helper()
	m, ok := gamedata.MaterialBySymbol(symbol)
	if !ok {
		t.Fatalf("no material %s", symbol)
	}
	return m
}

// countsOf returns the count of each holding, by symbol, as the tool hands
// them to engineering.
func countsOf(held []commander.MaterialHolding) map[string]int {
	out := map[string]int{}
	for _, h := range held {
		out[h.Symbol] = h.Count
	}
	return out
}

// tradeJSON is a result of engineering.Trade as the answer gives it: its
// target, count_planned, options and options_left_out, and no_trade_reason.
// The test writes the mapping out field by field, so that a field mapped
// from the wrong figure fails.
func tradeJSON(r engineering.TradeResult) map[string]any {
	target := map[string]any{
		"name": r.Target.Name, "symbol": r.Target.Symbol, "category": string(r.Target.Category), "grade": r.Target.Grade, "held": r.Held,
	}
	out := map[string]any{"target": target}
	if r.HasCap {
		target["cap"], target["room"] = r.Cap, r.Room
		out["count_planned"] = r.CountPlanned
	}
	var options []any
	for _, o := range r.Options {
		row := map[string]any{
			"pay":       map[string]any{"name": o.Source.Name, "symbol": o.Source.Symbol, "grade": o.Source.Grade},
			"pay_count": o.Pay, "receive_count": o.Receive, "gives_whole_count": o.GivesWholeCount,
			"batch_pay": o.BatchPay, "batch_receive": o.BatchReceive, "held": o.Held, "left_after": o.LeftAfter,
		}
		if o.Kept > 0 {
			row["kept_for_plan"] = o.Kept
		}
		options = append(options, row)
	}
	if options != nil {
		out["options"] = options
	}
	if r.OptionsLeftOut > 0 {
		out["options_left_out"] = r.OptionsLeftOut
	}
	if r.NoTrade != "" {
		out["no_trade_reason"] = string(r.NoTrade)
	}
	return out
}

// checkTradeMapped fails the test unless the answer got gives r as the tool
// specifies, field for field, and nothing of a trade that r does not give.
func checkTradeMapped(t *testing.T, got map[string]any, r engineering.TradeResult) {
	t.Helper()
	want := tradeJSON(r)
	for _, k := range []string{"target", "count_planned", "options", "options_left_out", "no_trade_reason"} {
		w, wanted := want[k]
		g, given := got[k]
		if wanted != given {
			t.Errorf("%s given %v, want given %v: %v", k, given, wanted, g)
			continue
		}
		if wanted {
			sameJSON(t, k, g, w)
		}
	}
}

// TestMaterialTradeBuildsOutput checks that material_trade maps the trade
// engineering works out to the answer it specifies, for each kind of
// result and each part of its inputs that is not known.
func TestMaterialTradeBuildsOutput(t *testing.T) {
	wake := mustMaterial(t, "dataminedwake")

	t.Run("whole_count", func(t *testing.T) {
		fake := &fakeTracker{materials: tradeView(tradeHoldings()...)}
		_, got := answerTo(t, fake, materialTrade, tr1Args())
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: wake, Count: 10, Holdings: countsOf(tradeHoldings())}))

		// TR1's figures, written out: 60 of grade 4 pay for 10 of grade 5 at
		// 6 for 1; 30 of the other group's grade 5 pay for 5.
		sameJSON(t, "target", got["target"], map[string]any{
			"name": "Datamined Wake Exceptions", "symbol": "dataminedwake", "category": "encoded", "grade": 5, "held": 0, "cap": 100, "room": 100,
		})
		options := rowsOf(t, got, "options")
		if len(options) != 2 {
			t.Fatalf("options = %v, want two", options)
		}
		sameJSON(t, "the first option", options[0], map[string]any{
			"pay":       map[string]any{"name": "Eccentric Hyperspace Trajectories", "symbol": "hyperspacetrajectories", "grade": 4},
			"pay_count": 60, "receive_count": 10, "gives_whole_count": true, "batch_pay": 6, "batch_receive": 1, "held": 60, "left_after": 0,
		})
		sameJSON(t, "the second option", options[1], map[string]any{
			"pay":       map[string]any{"name": "Adaptive Encryptors Capture", "symbol": "adaptiveencryptors", "grade": 5},
			"pay_count": 30, "receive_count": 5, "gives_whole_count": false, "batch_pay": 6, "batch_receive": 1, "held": 30, "left_after": 0,
		})
		if got["trader_kind"] != "encoded" || got["count_asked"] != 10.0 || got["count_planned"] != 10.0 {
			t.Errorf("trader_kind, count_asked, count_planned = %v, %v, %v; want encoded, 10 and 10", got["trader_kind"], got["count_asked"], got["count_planned"])
		}
		if got["holdings_as_of"] != timestamp(materialsListedAt) || got["changes_since_list"] != 3.0 {
			t.Errorf("holdings_as_of, changes_since_list = %v, %v", got["holdings_as_of"], got["changes_since_list"])
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing", parts)
		}
		if w := warningsOf(t, got); len(w) != 0 {
			t.Errorf("warnings = %q, want none", w)
		}
		// With no plan, the tool asks for the materials alone.
		if !slices.Equal(fake.asked, []string{"materials"}) {
			t.Errorf("the tool asked %v, want the materials alone", fake.asked)
		}
	})

	t.Run("part_of_the_count", func(t *testing.T) {
		held := []commander.MaterialHolding{holding("hyperspacetrajectories", 30)}
		_, got := answerTo(t, &fakeTracker{materials: tradeView(held...)}, materialTrade, tr1Args())
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: wake, Count: 10, Holdings: countsOf(held)}))
		options := rowsOf(t, got, "options")
		if len(options) != 1 || options[0]["pay_count"] != 30.0 || options[0]["receive_count"] != 5.0 || options[0]["gives_whole_count"] != false {
			t.Errorf("options = %v, want 30 paid for 5, not the whole count", options)
		}
	})

	t.Run("count_cut_to_the_room", func(t *testing.T) {
		held := append(tradeHoldings(), holding("dataminedwake", 95))
		_, got := answerTo(t, &fakeTracker{materials: tradeView(held...)}, materialTrade, tr1Args())
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: wake, Count: 10, Holdings: countsOf(held)}))
		if got["count_asked"] != 10.0 || got["count_planned"] != 5.0 || objectOf(t, got, "target")["room"] != 5.0 {
			t.Errorf("count_asked, count_planned, target = %v, %v, %v; want 10, 5 and a room of 5", got["count_asked"], got["count_planned"], got["target"])
		}
		if first := rowsOf(t, got, "options")[0]; first["receive_count"] != 5.0 || first["gives_whole_count"] != true {
			t.Errorf("the first option = %v, want the 5 that fit, as the whole count", first)
		}
	})

	t.Run("at_cap", func(t *testing.T) {
		held := append(tradeHoldings(), holding("dataminedwake", 100))
		_, got := answerTo(t, &fakeTracker{materials: tradeView(held...)}, materialTrade, tr1Args())
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: wake, Count: 10, Holdings: countsOf(held)}))
		if got["no_trade_reason"] != "at_cap" || got["options"] != nil || got["count_planned"] != 0.0 {
			t.Errorf("no_trade_reason, options, count_planned = %v, %v, %v; want at_cap, none and 0", got["no_trade_reason"], got["options"], got["count_planned"])
		}
	})

	t.Run("cannot_be_traded", func(t *testing.T) {
		m := mustMaterial(t, "ancientbiologicaldata")
		if m.TraderGroup != "" {
			t.Fatalf("%s has a trader group; the test needs a material no trader deals in", m.Symbol)
		}
		_, got := answerTo(t, &fakeTracker{materials: tradeView(tradeHoldings()...)}, materialTrade, map[string]any{"material": m.Name, "count": 3})
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: m, Count: 3, Holdings: countsOf(tradeHoldings())}))
		if got["no_trade_reason"] != "cannot_be_traded" || got["trader_kind"] != nil {
			t.Errorf("no_trade_reason, trader_kind = %v, %v; want cannot_be_traded and none", got["no_trade_reason"], got["trader_kind"])
		}
	})

	t.Run("with_a_plan", func(t *testing.T) {
		// What the plan needs, as engineering_plan words it for the same
		// inputs: the trade keeps exactly that.
		_, plan := planAnswer(t, tradeInputsView(), rangeEntry())
		reserved := map[string]int{}
		for _, m := range rowsOf(t, plan, "materials") {
			reserved[m["symbol"].(string)] = int(m["need"].(float64))
		}
		need := reserved["hyperspacetrajectories"]
		if need == 0 {
			t.Fatalf("the plan needs no Eccentric Hyperspace Trajectories: %v", reserved)
		}

		fake := &fakeTracker{inputs: tradeInputsView()}
		_, got := answerTo(t, fake, materialTrade, withPlan(tr1Args(), rangeEntry()))
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: wake, Count: 10, Holdings: countsOf(tradeHoldings()), Reserved: reserved}))
		trajectories := rowWith(t, rowsOf(t, got, "options"), "held", 60.0)
		if trajectories["kept_for_plan"] != float64(need) || trajectories["left_after"].(float64) < float64(need) {
			t.Errorf("the option of the material the plan needs = %v, want %d kept and not spent", trajectories, need)
		}
		if encryptors := rowWith(t, rowsOf(t, got, "options"), "held", 30.0); encryptors["kept_for_plan"] != nil {
			t.Errorf("the option of a material the plan does not need = %v, want no kept_for_plan", encryptors)
		}
		if !slices.Equal(fake.asked, []string{"engineering_inputs"}) {
			t.Errorf("the tool asked %v, want the engineering inputs alone", fake.asked)
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing", parts)
		}

		// With the progress with the engineers not known, the plan is counted
		// from rank 1, and not_known names the progress.
		v := tradeInputsView()
		v.Engineers = commander.Engineers{Known: commander.NotInJournals}
		_, got = answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), rangeEntry()))
		if len(rowsOf(t, got, "options")) == 0 || !slices.Contains(notKnownParts(t, got), "engineer_progress") {
			t.Errorf("an answer with the progress not known = %v, want options and engineer_progress in not_known", got)
		}
	})

	// atRank3 is the trade's inputs with Felicity Farseer alone unlocked, at
	// rank 3, so the count of a frame shift drive lets the rank rise.
	atRank3 := func() commander.EngineeringInputsView { return withFarseer(tradeInputsView(), 3) }

	t.Run("kept_for_plan_is_the_plans_need", func(t *testing.T) {
		// Whatever the ranks, the trade keeps what engineering_plan says the
		// same plan needs: with a rank that rises over two entries, with a grade
		// marked, whose extra rolls neither counts, and with no rank known.
		notKnown := tradeInputsView()
		notKnown.Engineers = commander.Engineers{Known: commander.NotInJournals}
		for name, c := range map[string]struct {
			v    commander.EngineeringInputsView
			plan []any
			need int // of Eccentric Hyperspace Trajectories, one for each roll of grade 4
		}{
			"two entries, the rank rising": {atRank3(), []any{rangeEntry(), rangeEntry()}, 9},
			"a grade marked":               {withDrive(atRank3(), 3, 1), []any{driveTo(4)}, 5},
			"the progress not known":       {notKnown, []any{rangeEntry()}, 5},
		} {
			_, plan := planAnswer(t, c.v, c.plan...)
			reserved := map[string]int{}
			for _, m := range rowsOf(t, plan, "materials") {
				reserved[m["symbol"].(string)] = int(m["need"].(float64))
			}
			if reserved["hyperspacetrajectories"] != c.need {
				t.Errorf("%s: the plan needs %d trajectories, want %d", name, reserved["hyperspacetrajectories"], c.need)
			}
			_, got := answerTo(t, &fakeTracker{inputs: c.v}, materialTrade, withPlan(tr1Args(), c.plan...))
			checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: wake, Count: 10, Holdings: countsOf(tradeHoldings()), Reserved: reserved}))
			if row := rowWith(t, rowsOf(t, got, "options"), "held", 60.0); row["kept_for_plan"] != float64(c.need) {
				t.Errorf("%s: kept_for_plan = %v, want the plan's need of %d", name, row["kept_for_plan"], c.need)
			}
		}
	})

	t.Run("kept_for_plan_note", func(t *testing.T) {
		notKnown := tradeInputsView()
		notKnown.Engineers = commander.Engineers{Known: commander.NotInJournals}
		for name, c := range map[string]struct {
			v      commander.EngineeringInputsView
			entry  map[string]any
			marked int
		}{
			"the rank rises, nothing marked": {atRank3(), kindTo(5), 0},
			"one grade marked":               {withDrive(atRank3(), 3, 1), driveTo(5), 1},
			"two grades marked":              {withDrive(withFarseer(tradeInputsView(), 1), 3, 0.8), driveTo(4), 2},
			"the progress not known":         {notKnown, rangeEntry(), 0},
		} {
			// The trade counts the grades engineering_plan marks.
			_, plan := planAnswer(t, c.v, c.entry)
			if n := markedGrades(t, plan); n != c.marked || plan["estimate"] != true {
				t.Errorf("%s: engineering_plan marks %d grades, estimate %v; want %d and true", name, n, plan["estimate"], c.marked)
			}
			_, got := answerTo(t, &fakeTracker{inputs: c.v}, materialTrade, withPlan(tr1Args(), c.entry))
			if got["kept_for_plan_note"] != keptForPlanNoteOf(c.marked) {
				t.Errorf("%s: kept_for_plan_note = %q, want the note of %d grades marked", name, got["kept_for_plan_note"], c.marked)
			}
			if len(rowsOf(t, got, "options")) == 0 {
				t.Errorf("%s: the answer = %v, want a trade beside the note", name, got)
			}
		}
	})

	t.Run("no_note_without_a_plan", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: tradeView(tradeHoldings()...)}, materialTrade, tr1Args())
		if note, ok := got["kept_for_plan_note"]; ok {
			t.Errorf("kept_for_plan_note = %q with no plan", note)
		}
		// A plan whose needs could not be worked out keeps nothing, so it
		// has no note either.
		v := atRank3()
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got = answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), ep1Entry()))
		if note, ok := got["kept_for_plan_note"]; ok {
			t.Errorf("kept_for_plan_note = %q for a plan whose needs are not known", note)
		}
	})

	t.Run("no_note_when_the_count_is_exact", func(t *testing.T) {
		done := withDrive(tradeInputsView(), 5, 1)
		done.Engineers = commander.Engineers{Known: commander.NotInJournals}
		for name, c := range map[string]struct {
			v     commander.EngineeringInputsView
			entry map[string]any
		}{
			"every engineer at rank 5":         {tradeInputsView(), rangeEntry()},
			"a rise that changes no count":     {atRank3(), kindTo(3)},
			"finished, the progress not known": {done, driveTo(5)},
		} {
			_, got := answerTo(t, &fakeTracker{inputs: c.v}, materialTrade, withPlan(tr1Args(), c.entry))
			if note, ok := got["kept_for_plan_note"]; ok {
				t.Errorf("%s: kept_for_plan_note = %q for an exact count", name, note)
			}
		}
		_, got := answerTo(t, &fakeTracker{inputs: tradeInputsView()}, materialTrade, withPlan(tr1Args(), rangeEntry()))
		if !strings.Contains(fmt.Sprint(got["options"]), "kept_for_plan") {
			t.Errorf("the answer = %v, want options that keep for the plan", got)
		}
	})

	t.Run("plan_with_loadout_not_known", func(t *testing.T) {
		v := tradeInputsView()
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), ep1Entry()))
		for _, k := range []string{"target", "options", "count_planned", "options_left_out", "no_trade_reason", "holdings_as_of", "changes_since_list"} {
			if _, ok := got[k]; ok {
				t.Errorf("the answer has %s; a plan on a loadout not known gives no trade", k)
			}
		}
		if nk := notKnownEntry(t, got, "loadout"); !strings.Contains(nk["how_to_get_it"].(string), "next loadout") {
			t.Errorf("not_known's loadout = %v, want the way to make the game write it", nk)
		}
		if got["count_asked"] != 10.0 || got["trader_kind"] != "encoded" {
			t.Errorf("count_asked, trader_kind = %v, %v; want 10 and encoded", got["count_asked"], got["trader_kind"])
		}
	})

	t.Run("plan_of_module_kinds_with_loadout_not_known", func(t *testing.T) {
		v := tradeInputsView()
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), rangeEntry()))
		if len(rowsOf(t, got, "options")) == 0 || got["target"] == nil {
			t.Errorf("a plan of kinds of module = %v, want a trade", got)
		}
		if slices.Contains(notKnownParts(t, got), "loadout") {
			t.Errorf("not_known = %v names the loadout, which a plan of kinds of module does not need", notKnownParts(t, got))
		}
	})

	t.Run("holdings_not_known", func(t *testing.T) {
		v := tradeView()
		v.Materials = commander.Materials{Known: commander.NotInJournals}
		_, got := answerTo(t, &fakeTracker{materials: v}, materialTrade, tr1Args())
		for _, k := range []string{"target", "options", "count_planned", "no_trade_reason", "holdings_as_of", "changes_since_list"} {
			if _, ok := got[k]; ok {
				t.Errorf("the answer has %s; the materials held are not known", k)
			}
		}
		if nk := notKnownEntry(t, got, "holdings"); !strings.Contains(nk["how_to_get_it"].(string), "login") {
			t.Errorf("not_known's holdings = %v, want what makes the game write them", nk)
		}
		// A reason that holds whatever is held is still given.
		_, got = answerTo(t, &fakeTracker{materials: v}, materialTrade, map[string]any{"material": "ancientbiologicaldata", "count": 1})
		if got["no_trade_reason"] != "cannot_be_traded" || got["target"] != nil {
			t.Errorf("no_trade_reason, target = %v, %v; want cannot_be_traded and none", got["no_trade_reason"], got["target"])
		}
	})

	t.Run("more_options_than_the_limit", func(t *testing.T) {
		// Every other raw material, 200 of each.
		target := mustMaterial(t, "antimony")
		var held []commander.MaterialHolding
		for _, m := range gamedata.AllMaterials() {
			if m.Category == gamedata.CategoryRaw && m.Symbol != target.Symbol {
				held = append(held, holding(m.Symbol, 200))
			}
		}
		r := engineering.Trade(engineering.TradeRequest{Target: target, Count: 1, Holdings: countsOf(held)})
		if r.OptionsLeftOut == 0 {
			t.Fatalf("the trade has %d options, none left out; the test needs more than %d", len(r.Options), engineering.MaxTradeOptions)
		}
		_, got := answerTo(t, &fakeTracker{materials: tradeView(held...)}, materialTrade, map[string]any{"material": target.Name, "count": 1})
		checkTradeMapped(t, got, r)
		if n := len(rowsOf(t, got, "options")); n != engineering.MaxTradeOptions || got["options_left_out"] != float64(r.OptionsLeftOut) {
			t.Errorf("%d options and %v left out, want %d and %d", n, got["options_left_out"], engineering.MaxTradeOptions, r.OptionsLeftOut)
		}
	})

	t.Run("row_in_doubt", func(t *testing.T) {
		m := mustMaterial(t, "tg_abrasion02")
		if m.Unsure == "" {
			t.Fatalf("%s is not in doubt; the test needs a row that is", m.Symbol)
		}
		_, got := answerTo(t, &fakeTracker{materials: tradeView(tradeHoldings()...)}, materialTrade, map[string]any{"material": m.Name, "count": 1})
		checkTradeMapped(t, got, engineering.Trade(engineering.TradeRequest{Target: m, Count: 1, Holdings: countsOf(tradeHoldings())}))
		if w := warningsWith(t, got, "materials table marks", m.Symbol, "in doubt", m.Unsure); len(w) != 1 {
			t.Errorf("warnings = %q, want one that gives the row's reason", warningsOf(t, got))
		}
		if objectOf(t, got, "target")["cap"] != nil {
			t.Errorf("target = %v, want no cap for a row in doubt", got["target"])
		}
	})
}

// TestMaterialTradeUnknownMaterial checks that a name that matches no
// material gets the closest names back, in an error result, before the
// tracker is asked; and that an entry of the plan that cannot be resolved is
// worded as engineering_plan words it.
func TestMaterialTradeUnknownMaterial(t *testing.T) {
	fake := &fakeTracker{materials: tradeView(tradeHoldings()...)}
	text := errorTextOf(t, fake, materialTrade, map[string]any{"material": "Datamined Wake Exeptions", "count": 10})
	for _, want := range []string{`No material is named "Datamined Wake Exeptions"`, "closest names", `"Datamined Wake Exceptions"`, "in material"} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}

	t.Run("nothing_close", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{}, materialTrade, map[string]any{"material": "qqqqqqqqqqqqqqqqqqqq", "count": 1})
		if !strings.Contains(text, `No material is named "qqqqqqqqqqqqqqqqqqqq"`) || !strings.Contains(text, "Call materials") {
			t.Errorf("the error = %q, want one that names it and says to call materials", text)
		}
	})

	t.Run("plan_entry_not_found", func(t *testing.T) {
		entry := rangeEntry()
		entry["blueprint"] = "Made Up Blueprint"
		text := errorTextOf(t, &fakeTracker{inputs: tradeInputsView()}, materialTrade, withPlan(tr1Args(), entry))
		if !strings.Contains(text, `Entry 1: no single blueprint of the Frame Shift Drive is named "Made Up Blueprint"`) {
			t.Errorf("the error = %q, want engineering_plan's words for the entry", text)
		}
	})
}

// schemaOfMaterialTrade checks that the limits of material_trade's schema
// are the domain's, and that the schema and the handler refuse what they
// limit before the tracker is asked.
func schemaOfMaterialTrade(t *testing.T) {
	fake := &fakeTracker{materials: tradeView(tradeHoldings()...), inputs: tradeInputsView()}
	cs, _ := connect(t, fake)
	tool := listedTool(t, cs, materialTrade)
	props := viewOf(t, tool.InputSchema).Properties
	if keys := slices.Sorted(maps.Keys(props)); !slices.Equal(keys, []string{"count", "material", "plan"}) {
		t.Errorf("the schema's properties are %v, want count, material and plan", keys)
	}
	count := props["count"]
	if count.Minimum == nil || *count.Minimum != 1 || count.Maximum == nil || *count.Maximum != gamedata.MaxMaterialCap {
		t.Errorf("count minimum, maximum = %v, %v; want 1, %d", count.Minimum, count.Maximum, gamedata.MaxMaterialCap)
	}
	plan := props["plan"]
	if plan.MaxItems == nil || *plan.MaxItems != engineering.MaxPlanEntries || plan.Items == nil {
		t.Fatalf("plan maxItems, items = %v, %+v; want %d entries", plan.MaxItems, plan.Items, engineering.MaxPlanEntries)
	}
	grade := plan.Items.Properties["target_grade"]
	if grade.Minimum == nil || *grade.Minimum != 1 || grade.Maximum == nil || *grade.Maximum != engineering.MaxGrade {
		t.Errorf("plan target_grade minimum, maximum = %v, %v; want 1, %d", grade.Minimum, grade.Maximum, engineering.MaxGrade)
	}
	required, _ := asMap(t, tool.InputSchema)["required"].([]any)
	if fmt.Sprint(required) != "[material count]" {
		t.Errorf("required = %v, want material and count", required)
	}

	var tooMany []any
	for range engineering.MaxPlanEntries + 1 {
		tooMany = append(tooMany, rangeEntry())
	}
	badGrade := rangeEntry()
	badGrade["target_grade"] = engineering.MaxGrade + 1
	longLabel := rangeEntry()
	longLabel["label"] = strings.Repeat("L", 41)
	for _, args := range []map[string]any{
		{"material": "Iron", "count": 0}, {"material": "Iron", "count": gamedata.MaxMaterialCap + 1}, {"material": "Iron", "count": 1.5},
		{"material": "Iron"}, {"count": 1}, {},
		withPlan(tr1Args(), tooMany...), withPlan(tr1Args(), badGrade), withPlan(tr1Args(), longLabel),
	} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: materialTrade, Arguments: args})
		if err == nil && !res.IsError {
			t.Errorf("the call %v was accepted", args)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// TestPlanEntrySchemaIsShared checks that an entry of material_trade's plan
// has the schema of an entry of engineering_plan, limits and descriptions
// included, and that the two lists have the same limit.
func TestPlanEntrySchemaIsShared(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	list := func(tool, property string) map[string]any {
		props, _ := asMap(t, listedTool(t, cs, tool).InputSchema)["properties"].(map[string]any)
		l, ok := props[property].(map[string]any)
		if !ok {
			t.Fatalf("%s has no property %s", tool, property)
		}
		return l
	}
	entries, plan := list(engineeringPlan, "entries"), list(materialTrade, "plan")
	if entries["items"] == nil {
		t.Fatal("engineering_plan's entries have no item schema")
	}
	sameJSON(t, "material_trade's plan items", plan["items"], entries["items"])
	sameJSON(t, "material_trade's plan maxItems", plan["maxItems"], entries["maxItems"])
}

// TestMaterialTradeDescriptionSaysItsRules checks that the description says
// the trader's rates, that a trader deals in one kind of material, that each
// option pays with one material, how the options are ordered, and what a
// plan passed with the call is promised.
func TestMaterialTradeDescriptionSaysItsRules(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{materials: tradeView(tradeHoldings()...)})
	d := strings.ToLower(listedTool(t, cs, materialTrade).Description)
	for name, wants := range map[string][]string{
		"rates":                      {"6 for 1 a grade up", "1 for 3 a grade down", "6 for 1 between two groups", "multiplied together", "whole batches"},
		"one_kind_of_trader":         {"deals in one kind of material only", "raw, manufactured or encoded", "some materials cannot be traded at all"},
		"one_source_for_each_option": {"each option pays with one material alone"},
		"order": {
			"options that give the whole count come first", "the lowest cost first", "grade 1 units it would take to trade up to it within a group",
			"the one that pays fewer units comes first, then by name", "options that give only part of the count follow, the one that gives most first",
			fmt.Sprintf("at most %d options", engineering.MaxTradeOptions), "options_left_out",
		},
		"plan_is_left_alone": {"in the form engineering_plan takes", "no option spends a material below what the plan needs", "kept_for_plan"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
		})
	}
	for _, unwanted := range []string{"nearest", "find a trader", "finds a trader"} {
		if strings.Contains(d, unwanted) {
			t.Errorf("description says %q: the tool does not find a trader", unwanted)
		}
	}
}

// longestName is the length every name and symbol of the largest answer is
// counted at: longer than any in the game. The answer is also counted with
// kept_for_plan_note, at the largest count a plan can give, with ship and with
// options_ruled_out_by_plan.
const longestName = 60

// largestMaterialTrade is the largest answer: a full list of options, some
// left out, with every warning of the envelope given. Every material but the
// target is held at 300. The names and symbols come from the bundled table,
// which a test cannot lengthen, so the answer of the target whose answer is
// the longest is taken, and each of its names and symbols is counted at
// longestName characters, and each option with a kept_for_plan of three
// digits.
func largestMaterialTrade(t *testing.T) {
	fake := &fakeTracker{}
	cs, _ := connect(t, fake)

	size, full := 0, 0
	for _, target := range gamedata.AllMaterials() {
		var held []commander.MaterialHolding
		for _, m := range gamedata.AllMaterials() {
			if m.Symbol != target.Symbol {
				held = append(held, holding(m.Symbol, 300))
			}
		}
		v := tradeView(held...)
		v.Materials.ChangesSinceList = 999999999
		v.LoginArriving = true
		v.Warnings = largestWarnings()
		fake.mu.Lock()
		fake.materials = v
		fake.mu.Unlock()
		text, got := mcptest.Answer(t, callTool(t, cs, materialTrade, map[string]any{"material": target.Symbol, "count": 1}))
		options, _ := got["options"].([]any)
		if len(options) < engineering.MaxTradeOptions {
			continue
		}
		full++
		padded := len(text) + longestName*2 - len(target.Name) - len(target.Symbol)
		for _, o := range options {
			pay := o.(map[string]any)["pay"].(map[string]any)
			padded += longestName*2 - len(pay["name"].(string)) - len(pay["symbol"].(string)) + len(`"kept_for_plan":300,`)
		}
		size = max(size, padded)
	}
	if full == 0 {
		t.Fatalf("no target has %d options", engineering.MaxTradeOptions)
	}
	note, err := json.Marshal(keptForPlanNoteOf(engineering.MaxPlanEntries * engineering.MaxGrade))
	if err != nil {
		t.Fatal(err)
	}
	size += len(`"kept_for_plan_note":,`) + len(note)
	// The ship of a plan that names a fitted module, and every material of the
	// table ruled out by the plan.
	ship, err := json.Marshal(map[string]any{"type": longText(longestName), "id": uint64(math.MaxUint64)})
	if err != nil {
		t.Fatal(err)
	}
	size += len(`"ship":,`) + len(ship) + len(fmt.Sprintf(`"options_ruled_out_by_plan":%d,`, len(gamedata.AllMaterials())))
	t.Logf("largest answer, its names and symbols counted at %d characters: %d characters of a budget of %d", longestName, size, toolkit.ResultBudgetChars)
	if size > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", size, toolkit.ResultBudgetChars)
	}
}

// materialTradeFields are the property paths material_trade may answer with.
var materialTradeFields = append([]string{
	"ship", "ship.type", "ship.id", "target", "target.name", "target.symbol", "target.category", "target.grade", "target.held", "target.cap", "target.room",
	"trader_kind", "count_asked", "count_planned",
	"options", "options[]", "options[].pay", "options[].pay.name", "options[].pay.symbol", "options[].pay.grade",
	"options[].pay_count", "options[].receive_count", "options[].gives_whole_count", "options[].batch_pay", "options[].batch_receive",
	"options[].held", "options[].kept_for_plan", "options[].left_after",
	"options_left_out", "options_ruled_out_by_plan", "no_trade_reason", "kept_for_plan_note", "holdings_as_of", "changes_since_list",
}, envelopeFields...)

// onlyListedMaterialTrade fills the views with a marker in every text the
// tool does not show, and checks that the answer holds only material_trade's
// fields and none of the markers: its names come from the table, never from
// a view, and nothing of the loadout, the engineers or the plan's labels
// reaches it, nor of the ship but, with a plan that names a fitted module, its
// type and id.
func onlyListedMaterialTrade(t *testing.T) {
	marked := func(held []commander.MaterialHolding) []commander.MaterialHolding {
		for i := range held {
			held[i].Material.Name, held[i].Material.TraderGroup, held[i].Material.Unsure = "M-viewname", "M-viewgroup", "M-viewunsure"
		}
		return held
	}
	hidden := []string{"M-viewname", "M-viewgroup", "M-viewunsure", "M-entrylabel", "M-shipname", "M-shipident", "M-shiptypename", "M-journalname"}

	t.Run("no_plan", func(t *testing.T) {
		v := tradeView(marked(tradeHoldings())...)
		v.LoginArriving = true
		text, got := answerTo(t, &fakeTracker{materials: v}, materialTrade, tr1Args())
		onlyListed(t, text, got, materialTradeFields, nil)
		for _, h := range hidden {
			if strings.Contains(text, h) {
				t.Errorf("the answer holds %s, which no field shows", h)
			}
		}
		if got["target"] == nil || len(rowsOf(t, got, "options")) == 0 {
			t.Error("the answer has no target or options: the test no longer reaches them")
		}
	})

	t.Run("with_a_plan", func(t *testing.T) {
		v := tradeInputsView()
		v.Materials.Held = marked(v.Materials.Held)
		v.Ship = commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: "M-shiptypecode", TypeName: "M-shiptypename",
			ID: commander.Some(commander.ShipID(9301)), Name: commander.Some("M-shipname"), Ident: commander.Some("M-shipident"),
		}
		// At rank 3 with the one engineer, the rank rises on the way to grade
		// 4, so the answer has its note.
		v = withFarseer(v, 3)
		for i := range v.Engineers.Named {
			v.Engineers.Named[i].Name = commander.Some("M-journalname")
		}
		entry := rangeEntry()
		entry["label"] = "M-entrylabel"
		text, got := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), entry))
		onlyListed(t, text, got, materialTradeFields, nil)
		for _, h := range hidden {
			if strings.Contains(text, h) {
				t.Errorf("the answer holds %s, which no field shows", h)
			}
		}
		if !strings.Contains(text, `"kept_for_plan"`) || !strings.Contains(text, `"kept_for_plan_note"`) {
			t.Error("the answer has no kept_for_plan or kept_for_plan_note: the test no longer reaches them")
		}
	})

	t.Run("with_a_fitted_module", func(t *testing.T) {
		v := rheniumInputs()
		v.Materials.Held = marked(v.Materials.Held)
		v.Ship = commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: "M-shiptypecode", TypeName: "M-shiptypename",
			ID: commander.Some(commander.ShipID(9301)), Name: commander.Some("M-shipname"), Ident: commander.Some("M-shipident"),
		}
		entry := ep1Entry()
		entry["label"] = "M-entrylabel"
		text, got := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(rheniumArgs(), entry))
		onlyListed(t, text, got, materialTradeFields, map[string]string{"M-shiptypename": "ship.type"})
		for _, h := range append(slices.Clone(hidden), "M-shiptypecode") {
			if h != "M-shiptypename" && strings.Contains(text, h) {
				t.Errorf("the answer holds %s, which no field shows", h)
			}
		}
		if objectOf(t, got, "ship")["id"] != 9301.0 || got["options_ruled_out_by_plan"] == nil {
			t.Error("the answer has no ship.id or options_ruled_out_by_plan: the test no longer reaches them")
		}
	})
}

// rheniumInputs is planInputsView holding 2 Arsenic, which pays for Rhenium
// and of which ep1Entry's plan needs more.
func rheniumInputs() commander.EngineeringInputsView {
	v := planInputsView()
	v.Materials.Held = []commander.MaterialHolding{holding("arsenic", 2)}
	return v
}

// rheniumArgs is a call for 3 Rhenium.
func rheniumArgs() map[string]any { return map[string]any{"material": "Rhenium", "count": 3} }

// TestMaterialTradeCountsWhatThePlanRulesOut checks options_ruled_out_by_plan:
// engineering's count, given only above 0, so never without a plan or when the
// trade was not worked out.
func TestMaterialTradeCountsWhatThePlanRulesOut(t *testing.T) {
	const ruledOut = "options_ruled_out_by_plan"
	t.Run("all_that_could_pay_is_kept", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{inputs: rheniumInputs()}, materialTrade, withPlan(rheniumArgs(), ep1Entry()))
		if got[ruledOut] != 1.0 || got["options"] != nil || got["no_trade_reason"] != "nothing_to_pay_with" {
			t.Errorf("%s, options, no_trade_reason = %v, %v, %v; want 1, none and nothing_to_pay_with",
				ruledOut, got[ruledOut], got["options"], got["no_trade_reason"])
		}
	})
	t.Run("without_the_plan", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: tradeView(holding("arsenic", 2))}, materialTrade, rheniumArgs())
		requireAbsent(t, got, ruledOut)
		if len(rowsOf(t, got, "options")) != 1 {
			t.Errorf("options = %v, want the 2 Arsenic", got["options"])
		}
	})
	t.Run("the_plan_only_makes_an_option_worse", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{inputs: tradeInputsView()}, materialTrade, withPlan(tr1Args(), rangeEntry()))
		requireAbsent(t, got, ruledOut)
	})
	t.Run("holdings_not_known", func(t *testing.T) {
		v := rheniumInputs()
		v.Materials = commander.Materials{Known: commander.NotInJournals}
		_, got := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(rheniumArgs(), ep1Entry()))
		requireAbsent(t, got, ruledOut)
	})
}
