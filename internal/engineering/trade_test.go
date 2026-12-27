package engineering

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// tableMaterial returns the materials table's row for a symbol.
func tableMaterial(t testing.TB, symbol string) gamedata.Material {
	t.Helper()
	m, ok := gamedata.MaterialBySymbol(symbol)
	if !ok {
		t.Fatalf("the materials table has no %q", symbol)
	}
	return m
}

// madeUpMaterial builds a material by hand, for the rates of every pair of
// grades and for rows the table does not hold.
func madeUpMaterial(symbol string, cat gamedata.MaterialCategory, grade int, group, unsure string) gamedata.Material {
	return gamedata.Material{Symbol: symbol, Name: symbol, Category: cat, Grade: grade, TraderGroup: group, Unsure: unsure}
}

// madeUpInDoubt is a target with a trader group and a grade in doubt. No row
// of the table is in that state today, so the tests build one.
func madeUpInDoubt() gamedata.Material {
	return madeUpMaterial("madeupwakedata", gamedata.CategoryEncoded, 3, "Wake Scans", "made up: the grade is in doubt")
}

// rateCell is one cell of the trader's tables: pay for receive, or no trade.
type rateCell struct {
	pay, receive int
	ok           bool
}

func (c rateCell) String() string {
	if !c.ok {
		return "no trade"
	}
	return fmt.Sprintf("%d for %d", c.pay, c.receive)
}

func cell(pay, receive int) rateCell { return rateCell{pay, receive, true} }

var noTrade = rateCell{}

// checkRateTable checks TradeRate on every pair of grades against a table
// whose rows are the source's grade and columns the target's.
func checkRateTable(t *testing.T, sourceGroup, targetGroup string, want [5][5]rateCell) {
	for from := 1; from <= 5; from++ {
		for to := 1; to <= 5; to++ {
			t.Run(fmt.Sprintf("grade_%d_for_grade_%d", from, to), func(t *testing.T) {
				src := madeUpMaterial(fmt.Sprintf("src%d", from), gamedata.CategoryEncoded, from, sourceGroup, "")
				dst := madeUpMaterial(fmt.Sprintf("dst%d", to), gamedata.CategoryEncoded, to, targetGroup, "")
				pay, receive, ok := TradeRate(src, dst)
				got := rateCell{pay, receive, ok}
				if !ok {
					got = noTrade
				}
				if got != want[from-1][to-1] {
					t.Errorf("TradeRate(grade %d, grade %d) = %v, want %v", from, to, got, want[from-1][to-1])
				}
			})
		}
	}
}

func TestTradeRateSameGroup(t *testing.T) {
	checkRateTable(t, "Wake Scans", "Wake Scans", [5][5]rateCell{
		{noTrade, cell(6, 1), cell(36, 1), cell(216, 1), cell(1296, 1)},
		{cell(1, 3), noTrade, cell(6, 1), cell(36, 1), cell(216, 1)},
		{cell(1, 9), cell(1, 3), noTrade, cell(6, 1), cell(36, 1)},
		{cell(1, 27), cell(1, 9), cell(1, 3), noTrade, cell(6, 1)},
		{cell(1, 81), cell(1, 27), cell(1, 9), cell(1, 3), noTrade},
	})
}

func TestTradeRateOtherGroup(t *testing.T) {
	checkRateTable(t, "Shield Data", "Wake Scans", [5][5]rateCell{
		{cell(6, 1), cell(36, 1), cell(216, 1), cell(1296, 1), cell(7776, 1)},
		{cell(2, 1), cell(6, 1), cell(36, 1), cell(216, 1), cell(1296, 1)},
		{cell(2, 3), cell(2, 1), cell(6, 1), cell(36, 1), cell(216, 1)},
		{cell(2, 9), cell(2, 3), cell(2, 1), cell(6, 1), cell(36, 1)},
		{cell(2, 27), cell(2, 9), cell(2, 3), cell(2, 1), cell(6, 1)},
	})
}

func TestWhatCannotBeTraded(t *testing.T) {
	cannot := func(t *testing.T, from, to gamedata.Material) {
		t.Helper()
		if pay, receive, ok := TradeRate(from, to); ok {
			t.Errorf("TradeRate(%s, %s) = %d for %d, want no trade", from.Symbol, to.Symbol, pay, receive)
		}
	}
	t.Run("other_category", func(t *testing.T) {
		iron := tableMaterial(t, "iron")
		wake := tableMaterial(t, "dataminedwake")
		conductors := tableMaterial(t, "basicconductors")
		cannot(t, iron, wake)
		cannot(t, wake, iron)
		cannot(t, iron, conductors)
		cannot(t, conductors, wake)
		// Within one category the same grades trade, so the category alone
		// is what stops the trades above.
		if _, _, ok := TradeRate(tableMaterial(t, "carbon"), iron); !ok {
			t.Errorf("TradeRate(carbon, iron) is no trade, want a trade")
		}
	})
	t.Run("source_with_no_group", func(t *testing.T) {
		cannot(t, tableMaterial(t, "tg_structuraldata"), tableMaterial(t, "dataminedwake"))
		cannot(t, madeUpMaterial("nogroup", gamedata.CategoryEncoded, 4, "", ""), tableMaterial(t, "dataminedwake"))
	})
	t.Run("target_with_no_group", func(t *testing.T) {
		cannot(t, tableMaterial(t, "hyperspacetrajectories"), tableMaterial(t, "tg_structuraldata02"))
		cannot(t, tableMaterial(t, "hyperspacetrajectories"), madeUpMaterial("nogroup", gamedata.CategoryEncoded, 5, "", ""))
	})
	t.Run("target_grade_in_doubt", func(t *testing.T) {
		cannot(t, tableMaterial(t, "hyperspacetrajectories"), madeUpInDoubt())
		// As a source, a material whose grade is in doubt can still pay.
		if _, _, ok := TradeRate(madeUpInDoubt(), tableMaterial(t, "dataminedwake")); !ok {
			t.Errorf("a source whose grade is in doubt, with a trader group, cannot pay; want it to")
		}
	})
	t.Run("a_material_for_itself", func(t *testing.T) {
		for _, m := range gamedata.AllMaterials() {
			cannot(t, m, m)
		}
	})
}

// wantOption is what a test expects of one option.
type wantOption struct {
	source       string
	pay, receive int
	whole        bool
	batchPay     int
	batchReceive int
	held, kept   int
	leftAfter    int
}

// checkOption compares an option with what is expected of it.
func checkOption(t *testing.T, got TradeOption, want wantOption) {
	t.Helper()
	if got.Source.Symbol != want.source || got.Pay != want.pay || got.Receive != want.receive || got.GivesWholeCount != want.whole ||
		got.BatchPay != want.batchPay || got.BatchReceive != want.batchReceive || got.Held != want.held || got.Kept != want.kept || got.LeftAfter != want.leftAfter {
		t.Errorf("option = {source %s pay %d receive %d whole %t batch %d for %d held %d kept %d left %d}, want {source %s pay %d receive %d whole %t batch %d for %d held %d kept %d left %d}",
			got.Source.Symbol, got.Pay, got.Receive, got.GivesWholeCount, got.BatchPay, got.BatchReceive, got.Held, got.Kept, got.LeftAfter,
			want.source, want.pay, want.receive, want.whole, want.batchPay, want.batchReceive, want.held, want.kept, want.leftAfter)
	}
}

// onlyOption returns the one option of a result, failing when there is not
// exactly one.
func onlyOption(t *testing.T, r TradeResult) TradeOption {
	t.Helper()
	if len(r.Options) != 1 {
		t.Fatalf("options = %v, want exactly one", sources(r))
	}
	if r.NoTrade != "" {
		t.Errorf("NoTrade = %q with an option, want empty", r.NoTrade)
	}
	return r.Options[0]
}

// sources returns the symbols of a result's options, in order.
func sources(r TradeResult) []string {
	out := make([]string, len(r.Options))
	for i, o := range r.Options {
		out[i] = o.Source.Symbol
	}
	return out
}

func TestTradeBatches(t *testing.T) {
	wake := tableMaterial(t, "dataminedwake")         // encoded grade 5, Wake Scans, cap 100
	echoes := tableMaterial(t, "disruptedwakeechoes") // encoded grade 1, Wake Scans, cap 300
	t.Run("exact", func(t *testing.T) {
		r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: map[string]int{"hyperspacetrajectories": 60}})
		checkOption(t, onlyOption(t, r), wantOption{source: "hyperspacetrajectories", pay: 60, receive: 10, whole: true, batchPay: 6, batchReceive: 1, held: 60, leftAfter: 0})
		if r.CountAsked != 10 || r.CountPlanned != 10 || r.CutToRoom {
			t.Errorf("asked %d planned %d cut %t, want 10, 10, false", r.CountAsked, r.CountPlanned, r.CutToRoom)
		}
	})
	t.Run("overshoots_by_part_of_a_batch", func(t *testing.T) {
		// A grade 3 of another group gives 3 grade 1 units for 2: ten units
		// take four batches, which give twelve.
		r := Trade(TradeRequest{Target: echoes, Count: 10, Holdings: map[string]int{"scandatabanks": 100}})
		checkOption(t, onlyOption(t, r), wantOption{source: "scandatabanks", pay: 8, receive: 12, whole: true, batchPay: 2, batchReceive: 3, held: 100, leftAfter: 92})
	})
	t.Run("cut_to_the_room", func(t *testing.T) {
		r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: map[string]int{"dataminedwake": 95, "hyperspacetrajectories": 60}})
		if r.Held != 95 || r.Cap != 100 || !r.HasCap || r.Room != 5 || r.CountAsked != 10 || r.CountPlanned != 5 || !r.CutToRoom {
			t.Errorf("held %d cap %d (%t) room %d asked %d planned %d cut %t, want 95, 100 (true), 5, 10, 5, true",
				r.Held, r.Cap, r.HasCap, r.Room, r.CountAsked, r.CountPlanned, r.CutToRoom)
		}
		checkOption(t, onlyOption(t, r), wantOption{source: "hyperspacetrajectories", pay: 30, receive: 5, whole: true, batchPay: 6, batchReceive: 1, held: 60, leftAfter: 30})
	})
	t.Run("fewest_batches_would_pass_the_room", func(t *testing.T) {
		// One grade down gives 3 for 1. The room is 5: two batches would
		// give 6, so one batch is taken, and it gives fewer than planned.
		r := Trade(TradeRequest{Target: echoes, Count: 10, Holdings: map[string]int{"disruptedwakeechoes": 295, "fsdtelemetry": 100}})
		if r.Room != 5 || r.CountPlanned != 5 {
			t.Errorf("room %d planned %d, want 5, 5", r.Room, r.CountPlanned)
		}
		checkOption(t, onlyOption(t, r), wantOption{source: "fsdtelemetry", pay: 1, receive: 3, whole: false, batchPay: 1, batchReceive: 3, held: 100, leftAfter: 99})
	})
	t.Run("at_the_cap", func(t *testing.T) {
		for _, held := range []int{100, 120} {
			r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: map[string]int{"dataminedwake": held, "hyperspacetrajectories": 60}})
			if len(r.Options) != 0 || r.NoTrade != NoTradeAtCap || r.Room != 0 || r.CountPlanned != 0 {
				t.Errorf("held %d: options %v, NoTrade %q, room %d, planned %d; want none, %q, 0, 0", held, sources(r), r.NoTrade, r.Room, r.CountPlanned, NoTradeAtCap)
			}
		}
	})
}

func TestTradeNeverSpendsBelowThePlan(t *testing.T) {
	wake := tableMaterial(t, "dataminedwake")
	holdings := map[string]int{"hyperspacetrajectories": 60}
	t.Run("part_is_kept", func(t *testing.T) {
		r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: holdings, Reserved: map[string]int{"hyperspacetrajectories": 24}})
		checkOption(t, onlyOption(t, r), wantOption{source: "hyperspacetrajectories", pay: 36, receive: 6, whole: false, batchPay: 6, batchReceive: 1, held: 60, kept: 24, leftAfter: 24})
	})
	t.Run("all_is_kept", func(t *testing.T) {
		for _, kept := range []int{60, 56, 90} {
			r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: holdings, Reserved: map[string]int{"hyperspacetrajectories": kept}})
			if len(r.Options) != 0 || r.NoTrade != NoTradeNothingToPayWith {
				t.Errorf("kept %d: options %v, NoTrade %q; want none, %q", kept, sources(r), r.NoTrade, NoTradeNothingToPayWith)
			}
		}
	})
	t.Run("no_plan", func(t *testing.T) {
		for _, reserved := range []map[string]int{nil, {}, {"dataminedwake": 50, "iron": 10}} {
			r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: holdings, Reserved: reserved})
			checkOption(t, onlyOption(t, r), wantOption{source: "hyperspacetrajectories", pay: 60, receive: 10, whole: true, batchPay: 6, batchReceive: 1, held: 60, leftAfter: 0})
		}
	})
}

// tr1Holdings are the holdings of scenario TR1.
func tr1Holdings() map[string]int {
	return map[string]int{"hyperspacetrajectories": 60, "adaptiveencryptors": 30, "disruptedwakeechoes": 12, "iron": 100}
}

func TestTradePartialSources(t *testing.T) {
	wake := tableMaterial(t, "dataminedwake")
	r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: tr1Holdings()})
	if got, want := sources(r), []string{"hyperspacetrajectories", "adaptiveencryptors"}; !slices.Equal(got, want) {
		t.Fatalf("options = %v, want %v", got, want)
	}
	t.Run("gives_part", func(t *testing.T) {
		checkOption(t, r.Options[1], wantOption{source: "adaptiveencryptors", pay: 30, receive: 5, whole: false, batchPay: 6, batchReceive: 1, held: 30, leftAfter: 0})
	})
	t.Run("cannot_pay_for_one_batch", func(t *testing.T) {
		// Twelve grade 1 units cannot pay for one grade 5 unit, which costs
		// 1,296; iron is a raw material.
		for _, o := range r.Options {
			if o.Source.Symbol == "disruptedwakeechoes" || o.Source.Symbol == "iron" {
				t.Errorf("option pays with %s, want it left out", o.Source.Symbol)
			}
		}
		alone := Trade(TradeRequest{Target: wake, Count: 1, Holdings: map[string]int{"disruptedwakeechoes": 1295}})
		if len(alone.Options) != 0 || alone.NoTrade != NoTradeNothingToPayWith {
			t.Errorf("1,295 grade 1 units: options %v, NoTrade %q; want none, %q", sources(alone), alone.NoTrade, NoTradeNothingToPayWith)
		}
	})
}

func TestTradeOrder(t *testing.T) {
	wake := tableMaterial(t, "dataminedwake")
	order := func(t *testing.T, count int, holdings map[string]int, want []string) TradeResult {
		t.Helper()
		r := Trade(TradeRequest{Target: wake, Count: count, Holdings: holdings})
		if got := sources(r); !slices.Equal(got, want) {
			t.Errorf("options = %v, want %v", got, want)
		}
		return r
	}
	t.Run("whole_count_first", func(t *testing.T) {
		// The grade 4 of the target's group costs 12 × 216 = 2,592 but gives
		// 2 of 5; the grade 5 of another group costs 30 × 1,296 = 38,880
		// and gives all 5.
		order(t, 5, map[string]int{"hyperspacetrajectories": 12, "adaptiveencryptors": 30}, []string{"adaptiveencryptors", "hyperspacetrajectories"})
	})
	t.Run("lowest_cost_first", func(t *testing.T) {
		// The grade 3 of the target's group pays 36 units at a cost of
		// 36 × 36 = 1,296; the grade 5 of another group pays 6 at a cost of
		// 6 × 1,296 = 7,776.
		r := order(t, 1, map[string]int{"wakesolutions": 100, "adaptiveencryptors": 100}, []string{"wakesolutions", "adaptiveencryptors"})
		if len(r.Options) == 2 && (r.Options[0].Cost != 1296 || r.Options[1].Cost != 7776) {
			t.Errorf("costs = %d, %d; want 1296, 7776", r.Options[0].Cost, r.Options[1].Cost)
		}
	})
	t.Run("fewer_units_between_equals", func(t *testing.T) {
		// Each pair costs the same: 6 grade 4 units or 36 grade 3 units
		// (1,296); 6 grade 5 units of another group or 36 grade 4 units of
		// another group (7,776).
		order(t, 1, map[string]int{"wakesolutions": 100, "hyperspacetrajectories": 100, "encryptionarchives": 100, "adaptiveencryptors": 100},
			[]string{"hyperspacetrajectories", "wakesolutions", "adaptiveencryptors", "encryptionarchives"})
	})
	t.Run("name_breaks_the_last_tie", func(t *testing.T) {
		// Every grade 5 of another group pays 6 for 1 at one cost.
		order(t, 1, map[string]int{"shieldfrequencydata": 10, "embeddedfirmware": 10, "classifiedscandata": 10, "adaptiveencryptors": 10, "compactemissionsdata": 10},
			[]string{"compactemissionsdata", "adaptiveencryptors", "classifiedscandata", "embeddedfirmware", "shieldfrequencydata"})
	})
	t.Run("partial_sources_last", func(t *testing.T) {
		// Of ten wanted: the grade 5 of another group gives all; the grade 4
		// gives 5 at a cost of 30 × 216 = 6,480; the grade 3 gives 2 at a
		// cost of 72 × 36 = 2,592. The one that gives most comes first.
		r := order(t, 10, map[string]int{"wakesolutions": 72, "hyperspacetrajectories": 30, "adaptiveencryptors": 100},
			[]string{"adaptiveencryptors", "hyperspacetrajectories", "wakesolutions"})
		if len(r.Options) == 3 && (!r.Options[0].GivesWholeCount || r.Options[1].GivesWholeCount || r.Options[2].GivesWholeCount) {
			t.Errorf("gives the whole count = %t, %t, %t; want true, false, false", r.Options[0].GivesWholeCount, r.Options[1].GivesWholeCount, r.Options[2].GivesWholeCount)
		}
	})
	t.Run("at_most_ten", func(t *testing.T) {
		holdings := map[string]int{}
		for _, m := range gamedata.AllMaterials() {
			if m.Category == gamedata.CategoryEncoded && m.TraderGroup != "" && m.Symbol != wake.Symbol {
				holdings[m.Symbol] = 10000
			}
		}
		if len(holdings) <= MaxTradeOptions {
			t.Fatalf("the table gives %d sources; the test needs more than %d", len(holdings), MaxTradeOptions)
		}
		r := Trade(TradeRequest{Target: wake, Count: 1, Holdings: holdings})
		if len(r.Options) != MaxTradeOptions || r.OptionsLeftOut != len(holdings)-MaxTradeOptions {
			t.Fatalf("%d options and %d left out, want %d and %d", len(r.Options), r.OptionsLeftOut, MaxTradeOptions, len(holdings)-MaxTradeOptions)
		}
		// The ten kept are the cheapest: the four of the target's group, at
		// 1,296, then six of the other groups' grade 5s and grade 4s at 7,776.
		if got, want := sources(r)[:4], []string{"hyperspacetrajectories", "wakesolutions", "fsdtelemetry", "disruptedwakeechoes"}; !slices.Equal(got, want) {
			t.Errorf("first four options = %v, want %v", got, want)
		}
		for i, o := range r.Options {
			if i > 0 && o.Cost < r.Options[i-1].Cost {
				t.Errorf("option %d costs %d, below option %d's %d", i, o.Cost, i-1, r.Options[i-1].Cost)
			}
		}
		few := Trade(TradeRequest{Target: wake, Count: 1, Holdings: map[string]int{"hyperspacetrajectories": 10}})
		if few.OptionsLeftOut != 0 {
			t.Errorf("one option: %d left out, want 0", few.OptionsLeftOut)
		}
	})
}

func TestNoTradeReason(t *testing.T) {
	wake := tableMaterial(t, "dataminedwake")
	reason := func(t *testing.T, req TradeRequest, want NoTradeReason) TradeResult {
		t.Helper()
		r := Trade(req)
		if len(r.Options) != 0 || r.OptionsLeftOut != 0 || r.NoTrade != want {
			t.Errorf("%s: options %v (%d left out), NoTrade %q; want none, %q", req.Target.Symbol, sources(r), r.OptionsLeftOut, r.NoTrade, want)
		}
		return r
	}
	t.Run("cannot_be_traded", func(t *testing.T) {
		reason(t, TradeRequest{Target: tableMaterial(t, "tg_structuraldata"), Count: 1, Holdings: map[string]int{"scanarchives": 300}}, NoTradeCannotBeTraded)
		// A row with no trader group is cannot_be_traded whatever its grade.
		reason(t, TradeRequest{Target: tableMaterial(t, "tg_interdictiondata"), Count: 1, Holdings: map[string]int{"wakesolutions": 300}}, NoTradeCannotBeTraded)
		// The cannot_be_traded reason comes before at_cap.
		reason(t, TradeRequest{Target: tableMaterial(t, "guardian_vesselblueprint"), Count: 1, Holdings: map[string]int{"guardian_vesselblueprint": 100}}, NoTradeCannotBeTraded)
	})
	t.Run("grade_in_doubt", func(t *testing.T) {
		r := reason(t, TradeRequest{Target: madeUpInDoubt(), Count: 1, Holdings: map[string]int{"hyperspacetrajectories": 100}}, NoTradeGradeInDoubt)
		if r.HasCap || r.Cap != 0 || r.Room != 0 {
			t.Errorf("cap %d (%t), room %d; want no cap", r.Cap, r.HasCap, r.Room)
		}
	})
	t.Run("at_cap", func(t *testing.T) {
		reason(t, TradeRequest{Target: wake, Count: 1, Holdings: map[string]int{"dataminedwake": 100, "hyperspacetrajectories": 100}}, NoTradeAtCap)
	})
	t.Run("nothing_to_pay_with", func(t *testing.T) {
		reason(t, TradeRequest{Target: wake, Count: 10, Holdings: map[string]int{"iron": 100, "disruptedwakeechoes": 12}}, NoTradeNothingToPayWith)
		reason(t, TradeRequest{Target: wake, Count: 10}, NoTradeNothingToPayWith)
		// Each source's one batch would pass the room: 81 grade 1 units for
		// one grade 5 with room for 50.
		echoes := tableMaterial(t, "disruptedwakeechoes")
		reason(t, TradeRequest{Target: echoes, Count: 50, Holdings: map[string]int{"disruptedwakeechoes": 250, "dataminedwake": 10}}, NoTradeNothingToPayWith)
	})
}

func TestTradeCountsWhatThePlanRulesOut(t *testing.T) {
	rhenium := tableMaterial(t, "rhenium")    // raw grade 1, cap 300
	wake := tableMaterial(t, "dataminedwake") // encoded grade 5, cap 100
	ruledOut := func(t *testing.T, r TradeResult, want int) {
		t.Helper()
		if r.RuledOutByPlan != want {
			t.Errorf("%d materials ruled out by the plan, want %d", r.RuledOutByPlan, want)
		}
	}
	nothing := func(t *testing.T, r TradeResult, reason NoTradeReason) {
		t.Helper()
		if len(r.Options) != 0 || r.OptionsLeftOut != 0 || r.NoTrade != reason {
			t.Errorf("options %v (%d left out), NoTrade %q; want none, %q", sources(r), r.OptionsLeftOut, r.NoTrade, reason)
		}
	}
	t.Run("all_that_could_pay_is_kept", func(t *testing.T) {
		r := Trade(TradeRequest{Target: rhenium, Count: 3, Holdings: map[string]int{"arsenic": 2}, Reserved: map[string]int{"arsenic": 5}})
		nothing(t, r, NoTradeNothingToPayWith)
		ruledOut(t, r, 1)
	})
	t.Run("nothing_is_kept", func(t *testing.T) {
		for _, reserved := range []map[string]int{nil, {}, {"arsenic": 0}, {"arsenic": -5}} {
			r := Trade(TradeRequest{Target: rhenium, Count: 3, Holdings: map[string]int{"arsenic": 2}, Reserved: reserved})
			if o := onlyOption(t, r); o.Source.Symbol != "arsenic" {
				t.Errorf("kept %v: option pays with %s, want arsenic", reserved, o.Source.Symbol)
			}
			ruledOut(t, r, 0)
		}
	})
	t.Run("what_is_free_still_pays", func(t *testing.T) {
		r := Trade(TradeRequest{Target: rhenium, Count: 1, Holdings: map[string]int{"arsenic": 3}, Reserved: map[string]int{"arsenic": 2}})
		if o := onlyOption(t, r); o.Source.Symbol != "arsenic" || o.LeftAfter != 2 {
			t.Errorf("option %+v, want arsenic, 2 left", o)
		}
		ruledOut(t, r, 0)
	})
	t.Run("the_plan_makes_an_option_worse", func(t *testing.T) {
		r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: map[string]int{"hyperspacetrajectories": 60},
			Reserved: map[string]int{"hyperspacetrajectories": 30}})
		if o := onlyOption(t, r); o.Source.Symbol != "hyperspacetrajectories" || o.Receive != 5 || o.GivesWholeCount || o.Kept != 30 {
			t.Errorf("option %+v, want 5 for the trajectories not kept", o)
		}
		ruledOut(t, r, 0)
	})
	t.Run("could_not_pay_without_the_plan_either", func(t *testing.T) {
		r := Trade(TradeRequest{Target: wake, Count: 10, Holdings: map[string]int{"disruptedwakeechoes": 12},
			Reserved: map[string]int{"disruptedwakeechoes": 5}})
		nothing(t, r, NoTradeNothingToPayWith)
		ruledOut(t, r, 0)
	})
	t.Run("beside_an_option", func(t *testing.T) {
		r := Trade(TradeRequest{Target: rhenium, Count: 3, Holdings: map[string]int{"iron": 18, "arsenic": 2}, Reserved: map[string]int{"arsenic": 2}})
		if o := onlyOption(t, r); o.Source.Symbol != "iron" {
			t.Errorf("option pays with %s, want iron", o.Source.Symbol)
		}
		ruledOut(t, r, 1)
	})
	t.Run("one_batch_would_pass_the_room", func(t *testing.T) {
		// Room for 2, and one batch of arsenic gives 3: the plan is not what
		// keeps it from paying.
		r := Trade(TradeRequest{Target: rhenium, Count: 3, Holdings: map[string]int{"rhenium": 298, "arsenic": 1}, Reserved: map[string]int{"arsenic": 1}})
		nothing(t, r, NoTradeNothingToPayWith)
		ruledOut(t, r, 0)
	})
	t.Run("target_at_its_cap", func(t *testing.T) {
		r := Trade(TradeRequest{Target: rhenium, Count: 3, Holdings: map[string]int{"rhenium": 300, "arsenic": 2}, Reserved: map[string]int{"arsenic": 2}})
		nothing(t, r, NoTradeAtCap)
		ruledOut(t, r, 0)
	})
}

func TestTradeChangesNoArgument(t *testing.T) {
	req := TradeRequest{
		Target:   tableMaterial(t, "dataminedwake"),
		Count:    10,
		Holdings: map[string]int{"hyperspacetrajectories": 60, "Adaptiveencryptors": 30, "$disruptedwakeechoes_name;": 12, "iron": -5},
		Reserved: map[string]int{"hyperspacetrajectories": 6, "iron": 3},
	}
	target := req.Target
	holdings := maps.Clone(req.Holdings)
	reserved := maps.Clone(req.Reserved)
	first := Trade(req)
	second := Trade(req)
	if req.Target != target || req.Count != 10 || !maps.Equal(req.Holdings, holdings) || !maps.Equal(req.Reserved, reserved) {
		t.Errorf("Trade changed its request: %+v", req)
	}
	if !reflect.DeepEqual(first, second) {
		t.Errorf("two calls with one request differ:\n%+v\n%+v", first, second)
	}
	// A symbol in another of the journal's forms is the same material.
	if got, want := sources(first), []string{"hyperspacetrajectories", "adaptiveencryptors"}; !slices.Equal(got, want) {
		t.Errorf("options = %v, want %v", got, want)
	}
}

// fuzzCounts turns bytes into counts by symbol: each three bytes name a
// material of the table by index and a count from -32768 to 32767.
func fuzzCounts(data []byte, all []gamedata.Material) map[string]int {
	out := map[string]int{}
	for i := 0; i+3 <= len(data); i += 3 {
		m := all[int(data[i])%len(all)]
		out[m.Symbol] = int(int16(uint16(data[i+1])<<8 | uint16(data[i+2])))
	}
	return out
}

// FuzzTrade checks, for any target, count, holdings and plan, that no option
// pays more than is free to spend, receives more than the room, or has a
// count below one; that every option is a whole number of its batches; and
// that a result has options or a reason, never both.
func FuzzTrade(f *testing.F) {
	all := gamedata.AllMaterials()
	index := func(symbol string) byte {
		return byte(slices.IndexFunc(all, func(m gamedata.Material) bool { return m.Symbol == symbol }))
	}
	f.Add(index("dataminedwake"), 10, []byte{index("hyperspacetrajectories"), 0, 60, index("adaptiveencryptors"), 0, 30}, []byte{})
	f.Add(index("disruptedwakeechoes"), 50, []byte{index("disruptedwakeechoes"), 0, 250, index("fsdtelemetry"), 1, 0}, []byte{index("fsdtelemetry"), 0, 40})
	f.Add(index("iron"), 300, []byte{index("zinc"), 0xff, 0xff, index("vanadium"), 0x7f, 0xff}, []byte{index("vanadium"), 0x10, 0})
	f.Add(byte(255), -3, []byte{}, []byte{})
	f.Fuzz(func(t *testing.T, targetIndex byte, count int, holdingsData, reservedData []byte) {
		target := madeUpInDoubt()
		if int(targetIndex) < len(all) {
			target = all[targetIndex]
		}
		holdings := fuzzCounts(holdingsData, all)
		reserved := fuzzCounts(reservedData, all)
		r := Trade(TradeRequest{Target: target, Count: count, Holdings: holdings, Reserved: reserved})
		if (len(r.Options) == 0) == (r.NoTrade == "") {
			t.Fatalf("%d options with NoTrade %q", len(r.Options), r.NoTrade)
		}
		if len(r.Options) > MaxTradeOptions || r.OptionsLeftOut < 0 {
			t.Fatalf("%d options, %d left out", len(r.Options), r.OptionsLeftOut)
		}
		if r.CountPlanned > r.Room || r.Room < 0 || r.CountAsked < 1 {
			t.Fatalf("asked %d planned %d room %d", r.CountAsked, r.CountPlanned, r.Room)
		}
		for _, o := range r.Options {
			held := max(holdings[o.Source.Symbol], 0)
			free := max(held-max(reserved[o.Source.Symbol], 0), 0)
			switch {
			case o.Pay < 1 || o.Receive < 1:
				t.Fatalf("%s: pays %d for %d", o.Source.Symbol, o.Pay, o.Receive)
			case o.Pay > free:
				t.Fatalf("%s: pays %d with %d free to spend", o.Source.Symbol, o.Pay, free)
			case o.Receive > r.Room:
				t.Fatalf("%s: receives %d with room for %d", o.Source.Symbol, o.Receive, r.Room)
			case o.BatchPay < 1 || o.BatchReceive < 1 || o.Pay%o.BatchPay != 0 || o.Receive%o.BatchReceive != 0 || o.Pay/o.BatchPay != o.Receive/o.BatchReceive:
				t.Fatalf("%s: pays %d for %d in batches of %d for %d", o.Source.Symbol, o.Pay, o.Receive, o.BatchPay, o.BatchReceive)
			case o.LeftAfter != held-o.Pay || o.LeftAfter < o.Kept:
				t.Fatalf("%s: held %d, pays %d, keeps %d, left %d", o.Source.Symbol, held, o.Pay, o.Kept, o.LeftAfter)
			case o.GivesWholeCount != (o.Receive >= r.CountPlanned):
				t.Fatalf("%s: receives %d of %d, whole %t", o.Source.Symbol, o.Receive, r.CountPlanned, o.GivesWholeCount)
			}
		}
		if again := Trade(TradeRequest{Target: target, Count: count, Holdings: holdings, Reserved: reserved}); !reflect.DeepEqual(r, again) {
			t.Fatalf("two calls with one request differ")
		}
	})
}
