package statetools_test

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The name of the tool, as a client calls it.
const engineeringPlan = "engineering_plan"

// The ids of the engineers the plan tests unlock, the game's own.
const (
	professorPalin commander.EngineerID = 300220
	heraTani       commander.EngineerID = 300090
)

// The made-up times of a plan's inputs.
var (
	planLoadoutAt   = fixedNow.Add(-3 * time.Hour)
	planMaterialsAt = fixedNow.Add(-2 * time.Hour)
)

// planDrive is the engineering of the inputs' frame shift drive:
// FSD_LongRange at grade 3, a third done, with no experimental effect.
func planDrive() commander.FittedEngineering {
	e := engineered("FSD_LongRange", 3, 0.333333)
	e.Values = nil
	return e
}

// planInputsView is what a plan starts from, with made-up values: a ship
// whose frame shift drive has FSD_LongRange at grade 3 and a third done, with
// thrusters and a power plant with no engineering, two pulse lasers, a module
// no table holds and a paint job; three kinds of material held; and Felicity
// Farseer, Professor Palin and Hera Tani unlocked at rank 5.
func planInputsView() commander.EngineeringInputsView {
	at := engineersListedAt
	unlocked := func(id commander.EngineerID, rank int) commander.EngineerStanding {
		return ranked(standing(id, commander.StageUnlocked, at), rank, at)
	}
	return commander.EngineeringInputsView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 30, FilesWalked: 1}},
		Ship: commander.ShipIdentity{Known: commander.KnownYes, TypeCode: "asp", TypeName: "Asp Explorer", ID: commander.Some(commander.ShipID(3))},
		Loadout: commander.Loadout{
			Known: commander.KnownYes, ShipID: 3, AsOf: planLoadoutAt,
			Modules: []commander.Fitted{
				fitted("PaintJob", "paintjob_asp_default_01", plain()),
				fitted("FrameShiftDrive", "int_hyperdrive_size5_class5", planDrive()),
				fitted("MainEngines", "int_engine_size5_class5", plain()),
				fitted("PowerPlant", "int_powerplant_size5_class2", plain()),
				fitted("MediumHardpoint1", "hpt_pulselaser_gimbal_medium", plain()),
				fitted("MediumHardpoint2", "hpt_pulselaser_fixed_medium", plain()),
				fitted("Slot01_Size6", "int_madeup_size6_class5", plain()),
			},
		},
		Materials: commander.Materials{
			Known: commander.KnownYes, ListedAt: planMaterialsAt, ChangesSinceList: 4,
			Held: []commander.MaterialHolding{holding("disruptedwakeechoes", 40), holding("chemicalmanipulators", 2), holding("dataminedwake", 1)},
		},
		Engineers: commander.Engineers{
			Known: commander.KnownYes, ListedAt: at,
			Named: []commander.EngineerStanding{
				unlocked(felicityFarseer, 5), unlocked(professorPalin, 5), unlocked(heraTani, 5),
				standing(theDweller, commander.StageKnown, at),
			},
		},
	}
}

// ep1Entry is EP1's entry: the drive to grade 5 Increased Range with Mass
// Manager.
func ep1Entry() map[string]any {
	return map[string]any{"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive", "experimental_effect": "Mass Manager"}
}

// ep2Entries are EP2's entries: Dirty Drive Tuning with Drag Drives on the
// thrusters, and Overcharged on the power plant, each to grade 5.
func ep2Entries() []any {
	return []any{
		map[string]any{"blueprint": "Dirty Drive Tuning", "target_grade": 5, "fitted_module": "thrusters", "experimental_effect": "Drag Drives"},
		map[string]any{"blueprint": "Overcharged", "target_grade": 5, "fitted_module": "power plant"},
	}
}

// planAnswer returns the tool's answer to entries, given the inputs v, as
// text and decoded.
func planAnswer(t *testing.T, v commander.EngineeringInputsView, entries ...any) (string, map[string]any) {
	t.Helper()
	return answerTo(t, &fakeTracker{inputs: v}, engineeringPlan, map[string]any{"entries": entries})
}

// objectOf returns the object under key of an answer or a row.
func objectOf(t *testing.T, got map[string]any, key string) map[string]any {
	t.Helper()
	m, ok := got[key].(map[string]any)
	if !ok {
		t.Fatalf("%s is %T, want an object: %v", key, got[key], got[key])
	}
	return m
}

// ingredientsJSON maps a recipe's ingredients as the answer gives them.
func ingredientsJSON(in []gamedata.Ingredient) []any {
	out := []any{}
	for _, x := range in {
		m, _ := gamedata.MaterialBySymbol(x.Material)
		out = append(out, map[string]any{"name": m.Name, "count": float64(x.Count)})
	}
	return out
}

// sameJSON fails the test when got and want differ as JSON values.
func sameJSON(t *testing.T, what string, got, want any) {
	t.Helper()
	g, _ := json.Marshal(got)
	w, _ := json.Marshal(want)
	if string(g) != string(w) {
		t.Errorf("%s = %s, want %s", what, g, w)
	}
}

// numbersOf returns field of every row, as ints.
func numbersOf(rows []map[string]any, field string) []int {
	out := make([]int, len(rows))
	for i, r := range rows {
		n, _ := r[field].(float64)
		out[i] = int(n)
	}
	return out
}

// mustBlueprint and mustEffect find a row of the tables for a test, failing
// it when there is none.
func mustBlueprint(t *testing.T, g gamedata.ModuleGroup, name string) gamedata.Blueprint {
	t.Helper()
	b, ok, _ := gamedata.FindBlueprint(g, name)
	if !ok {
		t.Fatalf("no blueprint %q of %s", name, g)
	}
	return b
}

func mustEffect(t *testing.T, g gamedata.ModuleGroup, name string) gamedata.Effect {
	t.Helper()
	x, ok, _ := gamedata.FindEffect(g, name)
	if !ok {
		t.Fatalf("no effect %q of %s", name, g)
	}
	return x
}

// mustGroup finds a module group by a typed name.
func mustGroup(t *testing.T, name string) gamedata.ModuleGroup {
	t.Helper()
	g, ok, _ := gamedata.FindModuleGroup(name)
	if !ok {
		t.Fatalf("no module group %q", name)
	}
	return g
}

// checkShortfalls fails the test unless every row of materials has a
// shortfall of need less held, or 0 when that is below 0, and the rows come
// largest shortfall first, then largest need.
func checkShortfalls(t *testing.T, rows []map[string]any) {
	t.Helper()
	for _, r := range rows {
		need, held, short := r["need"].(float64), r["held"].(float64), r["shortfall"].(float64)
		if short != max(need-held, 0) {
			t.Errorf("%v: shortfall %v, want %v less %v", r["symbol"], short, need, held)
		}
	}
	if !slices.IsSortedFunc(rows, func(a, b map[string]any) int {
		return cmp.Or(cmp.Compare(b["shortfall"].(float64), a["shortfall"].(float64)), cmp.Compare(b["need"].(float64), a["need"].(float64)))
	}) {
		t.Errorf("the materials are not in order of shortfall, then need: %v", rows)
	}
}

// TestEngineeringPlanBuildsOutput checks that engineering_plan maps the plan
// engineering works out to the answer it specifies, for each part of a plan
// and each part of its inputs that is not known.
func TestEngineeringPlanBuildsOutput(t *testing.T) {
	fsd := mustGroup(t, "frame shift drive")

	t.Run("one_entry", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), ep1Entry())
		rows := rowsOf(t, got, "entries")
		if len(rows) != 1 {
			t.Fatalf("entries = %v, want one", rows)
		}
		e := rows[0]
		for k, want := range map[string]any{
			"label": "Entry 1: " + mustModule(t, "int_hyperdrive_size5_class5").Name, "module": mustModule(t, "int_hyperdrive_size5_class5").Name,
			"slot": "FrameShiftDrive", "blueprint": "Increased FSD Range", "target_grade": 5.0,
			"engineer": "Felicity Farseer", "engineer_assumed": true, "engineer_unlocked": true, "engineer_rank": 5.0, "rolls": 12.0,
		} {
			if e[k] != want {
				t.Errorf("%s = %v, want %v", k, e[k], want)
			}
		}
		sameJSON(t, "starts_at", e["starts_at"], map[string]any{"grade": 3, "progress_percent": 33.33, "from": "loadout"})
		grades := rowsOf(t, e, "grades")
		if got := numbersOf(grades, "rolls"); !slices.Equal(got, []int{2, 4, 5}) {
			t.Errorf("the grades' rolls are %v, want 2, 4 and 5", got)
		}
		b := mustBlueprint(t, fsd, "Increased Range")
		for i, g := range grades {
			recipe, _ := b.Recipe(3 + i)
			scaled := slices.Clone(recipe.Ingredients)
			for k := range scaled {
				scaled[k].Count *= int(g["rolls"].(float64))
			}
			sameJSON(t, fmt.Sprintf("grade %v's materials", g["grade"]), g["materials"], ingredientsJSON(scaled))
			if g["rank_must_rise_first"] != false {
				t.Errorf("grade %v must wait for the rank to rise; the rank is 5", g["grade"])
			}
		}
		effect := objectOf(t, e, "experimental_effect")
		sameJSON(t, "experimental_effect", effect, map[string]any{
			"name": "Mass Manager", "rolls": 1, "already_applied": false, "materials": ingredientsJSON(mustEffect(t, fsd, "Mass Manager").Ingredients),
		})
		if got["rolls_total"] != 12.0 || got["merc_coin_total"] != nil {
			t.Errorf("rolls_total, merc_coin_total = %v, %v; want 12 and none", got["rolls_total"], got["merc_coin_total"])
		}
		materials := rowsOf(t, got, "materials")
		checkShortfalls(t, materials)
		short := 0
		for _, m := range materials {
			if m["shortfall"].(float64) > 0 {
				short++
			}
			sameJSON(t, "used_by", m["used_by"], []any{e["label"]})
		}
		if got["kinds_short"] != float64(short) || short == 0 {
			t.Errorf("kinds_short = %v, want %d, above 0", got["kinds_short"], short)
		}
		echoes := rowWith(t, materials, "symbol", "disruptedwakeechoes")
		if echoes["held"] != 40.0 || echoes["category"] != "encoded" || echoes["grade"] != 1.0 || echoes["cap"] != 300.0 || echoes["need_above_cap"] != false {
			t.Errorf("the row of a material held = %v", echoes)
		}
		if got["holdings_as_of"] != timestamp(planMaterialsAt) || got["changes_since_list"] != 4.0 {
			t.Errorf("holdings_as_of, changes_since_list = %v, %v", got["holdings_as_of"], got["changes_since_list"])
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want nothing", parts)
		}
	})

	t.Run("several_entries", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), ep2Entries()...)
		rows := rowsOf(t, got, "entries")
		if n := len(rows); n != 2 {
			t.Fatalf("%d entries, want 2", n)
		}
		if got := fieldsOf(rows, "engineer"); fmt.Sprint(got) != "[Professor Palin Hera Tani]" {
			t.Errorf("the engineers are %v, want Professor Palin and Hera Tani", got)
		}
		for _, r := range rows {
			if g := numbersOf(rowsOf(t, r, "grades"), "rolls"); !slices.Equal(g, []int{1, 2, 3, 4, 5}) {
				t.Errorf("%v: the grades' rolls are %v, want 1 to 5", r["label"], g)
			}
			if r["starts_at"].(map[string]any)["from"] != "nothing" {
				t.Errorf("%v starts from %v, want nothing", r["label"], r["starts_at"])
			}
		}
		if got["rolls_total"] != 31.0 {
			t.Errorf("rolls_total = %v, want 31", got["rolls_total"])
		}
		materials := rowsOf(t, got, "materials")
		checkShortfalls(t, materials)
		for _, m := range materials {
			for _, l := range m["used_by"].([]any) {
				if !slices.Contains(fieldsOf(rows, "label"), l) {
					t.Errorf("%v is used by %v, which is no entry's label", m["symbol"], l)
				}
			}
		}
	})

	t.Run("effect", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), map[string]any{"blueprint": "Dirty Drive Tuning", "target_grade": 1, "module_kind": "thrusters", "experimental_effect": "Drag Drives"})
		e := rowsOf(t, got, "entries")[0]
		x := mustEffect(t, mustGroup(t, "thrusters"), "Drag Drives")
		sameJSON(t, "experimental_effect", e["experimental_effect"], map[string]any{"name": x.Name, "rolls": 1, "already_applied": false, "materials": ingredientsJSON(x.Ingredients)})
		if e["rolls"] != 2.0 || e["slot"] != nil || e["module"] != "Thrusters" {
			t.Errorf("rolls, slot, module = %v, %v, %v; want 2, none and Thrusters", e["rolls"], e["slot"], e["module"])
		}
	})

	t.Run("effect_already_applied", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering.Effect = commander.Some("special_fsd_heavy")
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		sameJSON(t, "experimental_effect", e["experimental_effect"], map[string]any{"name": "Mass Manager", "rolls": 0, "already_applied": true, "materials": []any{}})
		if e["rolls"] != 11.0 {
			t.Errorf("rolls = %v, want 11", e["rolls"])
		}
	})

	t.Run("effect_not_known", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering.EffectKnown = commander.NotKnownSinceAChange
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if x := objectOf(t, e, "experimental_effect"); x["rolls"] != 1.0 || x["already_applied"] != false {
			t.Errorf("experimental_effect = %v, want one roll, not said to be applied", x)
		}
		if !noteWith(e, "has not yet written which experimental effect", "may already be applied") {
			t.Errorf("notes = %v, want one that says the effect is not known", e["notes"])
		}
	})

	t.Run("engineer_assumed", func(t *testing.T) {
		named := ep1Entry()
		named["engineer"] = "Elvira Martuuk"
		v := planInputsView()
		v.Engineers.Named = append(v.Engineers.Named, ranked(standing(elviraMartuuk, commander.StageUnlocked, engineersListedAt), 3, engineersListedAt))
		_, got := planAnswer(t, v, ep1Entry(), named)
		rows := rowsOf(t, got, "entries")
		if rows[0]["engineer"] != "Felicity Farseer" || rows[0]["engineer_assumed"] != true {
			t.Errorf("the first entry's engineer = %v, assumed %v; want Felicity Farseer, the highest-ranked, assumed", rows[0]["engineer"], rows[0]["engineer_assumed"])
		}
		if rows[1]["engineer"] != "Elvira Martuuk" || rows[1]["engineer_assumed"] != false || rows[1]["engineer_rank"] != 3.0 {
			t.Errorf("the named entry's engineer = %v, assumed %v, rank %v; want Elvira Martuuk, named, at rank 3", rows[1]["engineer"], rows[1]["engineer_assumed"], rows[1]["engineer_rank"])
		}
	})

	t.Run("none_unlocked", func(t *testing.T) {
		v := planInputsView()
		v.Engineers.Named = nil
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if e["engineer"] != nil || e["engineer_rank"] != nil || e["engineer_unlocked"] != false || e["engineer_assumed"] != false {
			t.Errorf("the entry names an engineer: %v", e)
		}
		var want []any
		for _, o := range gamedata.OffersFor(fsd) {
			if o.MaxGrade >= 5 {
				en, _ := gamedata.EngineerByID(o.EngineerID)
				want = append(want, en.Name)
			}
		}
		slices.SortFunc(want, func(a, b any) int { return cmp.Compare(a.(string), b.(string)) })
		sameJSON(t, "engineers_who_offer_it", e["engineers_who_offer_it"], want)
		for _, g := range rowsOf(t, e, "grades") {
			if g["rank_must_rise_first"] != true {
				t.Errorf("grade %v is not counted at its own rank", g["grade"])
			}
		}
		if !noteWith(e, "No engineer who offers this to grade 5 is unlocked", "engineers_who_offer_it", "its own rank") {
			t.Errorf("notes = %v", e["notes"])
		}
	})

	t.Run("rank_must_rise_first", func(t *testing.T) {
		v := planInputsView()
		v.Engineers.Named = []commander.EngineerStanding{ranked(standing(felicityFarseer, commander.StageUnlocked, engineersListedAt), 3, engineersListedAt)}
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		grades := rowsOf(t, e, "grades")
		if rise := fieldsOf(grades, "rank_must_rise_first"); fmt.Sprint(rise) != "[false true true]" {
			t.Errorf("rank_must_rise_first = %v, want grade 3 at the rank and grades 4 and 5 above it", rise)
		}
		// Grade 3 at rank 3 takes three rolls, a third done; 4 and 5 are
		// counted at their own ranks, five rolls each.
		if r := numbersOf(grades, "rolls"); !slices.Equal(r, []int{4, 5, 5}) {
			t.Errorf("rolls = %v, want 4, 5 and 5", r)
		}
		if !noteWith(e, "rank with Felicity Farseer must rise before each grade marked rank_must_rise_first", "not counted here") {
			t.Errorf("notes = %v", e["notes"])
		}
	})

	t.Run("need_above_cap", func(t *testing.T) {
		// No plan of engineering.MaxPlanEntries entries needs more of a
		// material than a player can hold: the most, of Chemical Processors
		// for Scoop Rate Enhanced, stays under the cap. So this checks that
		// every row with a cap says whether its need is above it, and
		// TestPlanMaterialOutSaysANeedAboveTheCap maps one that is.
		var entries []any
		for range engineering.MaxPlanEntries {
			entries = append(entries, map[string]any{"blueprint": "Scoop Rate Enhanced", "target_grade": 4, "module_kind": "fuel scoop"})
		}
		_, got := planAnswer(t, planInputsView(), entries...)
		rows := rowsOf(t, got, "materials")
		for _, row := range rows {
			limit, capped := row["cap"].(float64)
			if !capped {
				t.Errorf("%v has no cap", row["symbol"])
				continue
			}
			if row["need_above_cap"] != (row["need"].(float64) > limit) {
				t.Errorf("%v: need %v, cap %v, need_above_cap %v", row["symbol"], row["need"], limit, row["need_above_cap"])
			}
		}
		row := rowWith(t, rows, "symbol", "chemicalprocessors")
		if n := len(row["used_by"].([]any)); n != engineering.MaxPlanEntries || row["need"].(float64) < 0.8*row["cap"].(float64) {
			t.Errorf("the row = %v, want one used by %d entries, near its cap", row, engineering.MaxPlanEntries)
		}
	})

	t.Run("merc_coin", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), map[string]any{"blueprint": "Scoop Rate Enhanced", "target_grade": 4, "module_kind": "fuel scoop"})
		b := mustBlueprint(t, mustGroup(t, "fuel scoop"), "Scoop Rate Enhanced")
		total := 0
		for _, g := range rowsOf(t, rowsOf(t, got, "entries")[0], "grades") {
			recipe, ok := b.Recipe(int(g["grade"].(float64)))
			want := recipe.MercCoin * int(g["rolls"].(float64))
			if !ok || want == 0 || g["merc_coin"] != float64(want) {
				t.Errorf("grade %v: merc_coin %v, want %d", g["grade"], g["merc_coin"], want)
			}
			total += want
		}
		if got["merc_coin_total"] != float64(total) {
			t.Errorf("merc_coin_total = %v, want %d", got["merc_coin_total"], total)
		}
		for _, m := range rowsOf(t, got, "materials") {
			if strings.Contains(strings.ToLower(fmt.Sprint(m["name"], m["symbol"])), "merc") {
				t.Errorf("Merc Coin is a row of materials: %v", m)
			}
		}
	})

	t.Run("row_in_doubt", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), map[string]any{"blueprint": "Scoop Rate Enhanced", "target_grade": 2, "module_kind": "fuel scoop"})
		b := mustBlueprint(t, mustGroup(t, "fuel scoop"), "Scoop Rate Enhanced")
		if w := warningsWith(t, got, "blueprints table marks Scoop Rate Enhanced as in doubt", b.Unsure); len(w) != 1 {
			t.Errorf("warnings = %v, want one that gives the blueprint's reason", warningsOf(t, got))
		}
	})

	t.Run("grade_with_no_recipe", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), map[string]any{"blueprint": "Scoop Rate Enhanced", "target_grade": 5, "module_kind": "fuel scoop", "label": "Scoop"})
		grades := rowsOf(t, rowsOf(t, got, "entries")[0], "grades")
		last := grades[len(grades)-1]
		sameJSON(t, "grade 5", last, map[string]any{"grade": 5, "rolls": last["rolls"], "rank_must_rise_first": last["rank_must_rise_first"], "materials": []any{}, "recipe_not_known": true})
		if w := warningsWith(t, got, "no agreed recipe for grade 5 of Scoop Rate Enhanced", `"Scoop"`, "totals leave it out"); len(w) != 1 {
			t.Errorf("warnings = %v, want one that says the totals leave grade 5 out", warningsOf(t, got))
		}
	})

	t.Run("early_move_note", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), ep1Entry())
		if note, _ := got["early_move_note"].(string); !strings.Contains(note, "one roll before") {
			t.Errorf("early_move_note = %v, want the note", got["early_move_note"])
		}
		// Grades of one to three rolls only.
		_, got = planAnswer(t, planInputsView(), map[string]any{"blueprint": "Increased Range", "target_grade": 3, "module_kind": "frame shift drive"})
		if _, ok := got["early_move_note"]; ok {
			t.Errorf("early_move_note = %v for grades of three rolls or fewer", got["early_move_note"])
		}
	})

	// atRank is the inputs with Felicity Farseer alone unlocked, at rank.
	atRank := func(rank int) commander.EngineeringInputsView {
		v := planInputsView()
		v.Engineers.Named = []commander.EngineerStanding{ranked(standing(felicityFarseer, commander.StageUnlocked, engineersListedAt), rank, engineersListedAt)}
		return v
	}
	// marked counts the grades of an answer marked rank_must_rise_first.
	marked := func(t *testing.T, got map[string]any) int {
		t.Helper()
		n := 0
		for _, e := range rowsOf(t, got, "entries") {
			for _, g := range rowsOf(t, e, "grades") {
				if g["rank_must_rise_first"] == true {
					n++
				}
			}
		}
		return n
	}

	t.Run("rank_rise_note", func(t *testing.T) {
		// At rank 3, grades 4 and 5 of EP1's entry are marked; the note,
		// the marks and the totals are those of the same plan.
		_, got := planAnswer(t, atRank(3), ep1Entry())
		if got["rank_rise_note"] != rankRiseNoteOf(2) || marked(t, got) != 2 {
			t.Errorf("rank_rise_note = %q with %d grades marked; want the note of 2 grades", got["rank_rise_note"], marked(t, got))
		}
		// The note changes no total: 4, 5 and 5 rolls and the effect's one.
		if got["rolls_total"] != 15.0 {
			t.Errorf("rolls_total = %v, want 15, the rolls of the grades and the effect", got["rolls_total"])
		}
		if !noteWith(rowsOf(t, got, "entries")[0], "must rise before each grade marked rank_must_rise_first") {
			t.Errorf("the entry's notes = %v, want its note on the rank as before", rowsOf(t, got, "entries")[0]["notes"])
		}
	})

	t.Run("rank_rise_note_of_one_grade", func(t *testing.T) {
		_, got := planAnswer(t, atRank(4), ep1Entry())
		if got["rank_rise_note"] != rankRiseNoteOf(1) || marked(t, got) != 1 {
			t.Errorf("rank_rise_note = %q with %d grades marked; want the note of 1 grade", got["rank_rise_note"], marked(t, got))
		}
	})

	t.Run("no_rank_rise_note", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), ep1Entry())
		if note, ok := got["rank_rise_note"]; ok || marked(t, got) != 0 {
			t.Errorf("rank_rise_note = %q with %d grades marked; want none, every engineer is at rank 5", note, marked(t, got))
		}
		// A plan whose grades are all at or below the rank has none either.
		_, got = planAnswer(t, atRank(3), map[string]any{"blueprint": "Increased Range", "target_grade": 3, "module_kind": "frame shift drive"})
		if note, ok := got["rank_rise_note"]; ok {
			t.Errorf("rank_rise_note = %q for grades at the rank", note)
		}
	})

	t.Run("rank_rise_note_when_progress_is_not_known", func(t *testing.T) {
		// Every grade is then counted at its own rank and marked: grades 3,
		// 4 and 5 of EP1's entry. The note says what the totals leave out,
		// and that the plan can take more, which holds whatever the reason.
		v := planInputsView()
		v.Engineers = commander.Engineers{Known: commander.NotInJournals}
		_, got := planAnswer(t, v, ep1Entry())
		if got["rank_rise_note"] != rankRiseNoteOf(3) || marked(t, got) != 3 {
			t.Errorf("rank_rise_note = %q with %d grades marked; want the note of 3 grades", got["rank_rise_note"], marked(t, got))
		}
		notKnownEntry(t, got, "engineer_progress")
	})

	t.Run("loadout_not_known", func(t *testing.T) {
		v := planInputsView()
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got := planAnswer(t, v, ep1Entry())
		for _, k := range []string{"entries", "materials", "rolls_total", "kinds_short", "early_move_note", "rank_rise_note", "holdings_as_of"} {
			if _, ok := got[k]; ok {
				t.Errorf("the answer has %s; a plan on a loadout not known has none", k)
			}
		}
		if nk := notKnownEntry(t, got, "loadout"); !strings.Contains(nk["how_to_get_it"].(string), "next loadout") {
			t.Errorf("not_known's loadout = %v, want the way to make the game write it", nk)
		}
		// A plan for a kind of module needs no loadout.
		_, got = planAnswer(t, v, map[string]any{"blueprint": "Increased Range", "target_grade": 5, "module_kind": "frame shift drive"})
		if len(rowsOf(t, got, "entries")) != 1 || slices.Contains(notKnownParts(t, got), "loadout") {
			t.Errorf("a plan for a kind of module = %v", got)
		}
	})

	t.Run("materials_not_known", func(t *testing.T) {
		v := planInputsView()
		v.Materials = commander.Materials{Known: commander.NotInJournals}
		_, got := planAnswer(t, v, ep1Entry())
		for _, k := range []string{"kinds_short", "holdings_as_of", "changes_since_list"} {
			if _, ok := got[k]; ok {
				t.Errorf("the answer has %s", k)
			}
		}
		rows := rowsOf(t, got, "materials")
		for _, m := range rows {
			if m["held"] != nil || m["shortfall"] != nil || m["need"].(float64) <= 0 {
				t.Errorf("the row %v holds more than the need", m)
			}
		}
		if len(rows) == 0 || got["rolls_total"] != 12.0 {
			t.Errorf("materials, rolls_total = %v, %v; want the needs and 12", rows, got["rolls_total"])
		}
		notKnownEntry(t, got, "holdings")
	})

	t.Run("engineers_not_known", func(t *testing.T) {
		v := planInputsView()
		v.Engineers = commander.Engineers{Known: commander.NotInJournals}
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if e["engineer"] != nil || e["engineers_who_offer_it"] == nil {
			t.Errorf("the entry = %v, want it planned as if none were unlocked", e)
		}
		if !noteWith(e, "progress with the engineers is not known", "as if none who offers it to grade 5 were unlocked", "engineers_who_offer_it", "its own rank") {
			t.Errorf("notes = %v, want one that says the entry is counted as if none were unlocked", e["notes"])
		}
		if noteWith(e, "No engineer who offers this") {
			t.Errorf("notes = %v: a note says as a fact that no engineer is unlocked", e["notes"])
		}
		notKnownEntry(t, got, "engineer_progress")

		// An engineer named is counted as if not unlocked, and the note
		// says so rather than that the rank must rise.
		named := ep1Entry()
		named["engineer"] = "Felicity Farseer"
		_, got = planAnswer(t, v, named)
		e = rowsOf(t, got, "entries")[0]
		if !noteWith(e, "progress with the engineers is not known", "as if Felicity Farseer were not unlocked", "rank_must_rise_first") {
			t.Errorf("notes = %v, want one that says the engineer is counted as if not unlocked", e["notes"])
		}
		if noteWith(e, "must rise before") {
			t.Errorf("notes = %v: a note says as a fact that the rank must rise", e["notes"])
		}
	})

	t.Run("another_blueprint_replaced", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering = engineered("FSD_FastBoot", 4, 0.5)
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if !noteWith(e, "blueprint in place, "+mustBlueprint(t, fsd, "FSD_FastBoot").Name+", is replaced", "starts from grade 1", "clears the experimental effect") {
			t.Errorf("notes = %v, want one that names the blueprint replaced", e["notes"])
		}
		sameJSON(t, "starts_at", e["starts_at"], map[string]any{"grade": 1, "progress_percent": 0, "from": "nothing"})
		if n := len(rowsOf(t, e, "grades")); n != 5 {
			t.Errorf("%d grades, want 5", n)
		}
	})

	t.Run("blueprint_of_another_kind_replaced", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering = engineered("Engine_Dirty", 2, 0.5)
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if !noteWith(e, "blueprint in place, "+mustBlueprint(t, mustGroup(t, "thrusters"), "Dirty Drive Tuning").Name+", is replaced", "starts from grade 1") {
			t.Errorf("notes = %v, want one that names the blueprint replaced, by the table's name", e["notes"])
		}
	})

	t.Run("blueprint_in_place_not_in_table", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering = engineered("Made_Up_Blueprint", 3, 0.5)
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if !noteWith(e, "blueprint in place, a blueprint the server's table does not know, is replaced", "starts from grade 1") {
			t.Errorf("notes = %v, want one that says the table does not know the blueprint replaced", e["notes"])
		}
		if strings.Contains(fmt.Sprint(e["notes"]), "Made_Up_Blueprint") {
			t.Errorf("notes = %v: the journal's name of the blueprint reaches the model", e["notes"])
		}
	})

	t.Run("already_done", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering = engineered("FSD_LongRange", 5, 1)
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		sameJSON(t, "grades", e["grades"], []any{})
		if e["rolls"] != 1.0 {
			t.Errorf("rolls = %v, want 1, the experimental effect's", e["rolls"])
		}
		if !noteWith(e, "already has this blueprint at grade 5", "takes no more rolls") {
			t.Errorf("notes = %v, want one that says the blueprint is done", e["notes"])
		}
	})

	t.Run("engineering_not_known", func(t *testing.T) {
		v := planInputsView()
		v.Loadout.Modules[1].Engineering.Known = commander.NotKnownSinceAChange
		_, got := planAnswer(t, v, ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		sameJSON(t, "starts_at", e["starts_at"], map[string]any{"grade": 1, "progress_percent": 0, "from": "nothing"})
		if !noteWith(e, "has not yet written this module's engineering", "starts from nothing") {
			t.Errorf("notes = %v, want one that says the engineering is not known", e["notes"])
		}
	})

	t.Run("labels", func(t *testing.T) {
		label := strings.Repeat("L", 40)
		entries := ep2Entries()
		entries[0].(map[string]any)["label"] = label
		_, got := planAnswer(t, planInputsView(), entries...)
		rows := rowsOf(t, got, "entries")
		if rows[0]["label"] != label || rows[1]["label"] != "Entry 2: "+mustModule(t, "int_powerplant_size5_class2").Name {
			t.Errorf("labels = %v, want the one given and one of the place and the module", fieldsOf(rows, "label"))
		}
		for _, m := range rowsOf(t, got, "materials") {
			for _, l := range m["used_by"].([]any) {
				if l != rows[0]["label"] && l != rows[1]["label"] {
					t.Errorf("used_by holds %v", l)
				}
			}
		}
	})
}

// mustModule returns the module table's row of a code.
func mustModule(t *testing.T, code string) gamedata.Module {
	t.Helper()
	m, ok := gamedata.ModuleByCode(code)
	if !ok {
		t.Fatalf("no module %s", code)
	}
	return m
}

// noteWith reports whether one of an entry's notes holds every one of words.
func noteWith(entry map[string]any, words ...string) bool {
	notes, _ := entry["notes"].([]any)
	for _, n := range notes {
		s, _ := n.(string)
		all := true
		for _, w := range words {
			all = all && strings.Contains(s, w)
		}
		if all {
			return true
		}
	}
	return false
}

// schemaOfEngineeringPlan checks that the limits of engineering_plan's
// schema are engineering's, and that the schema and the handler refuse what
// they limit before the tracker is asked.
func schemaOfEngineeringPlan(t *testing.T) {
	fake := &fakeTracker{inputs: planInputsView()}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, engineeringPlan).InputSchema).Properties
	if len(props) != 2 {
		t.Errorf("the schema has %d properties, want entries and ship_id", len(props))
	}
	checkShipIDSchema(t, cs, fake, engineeringPlan, map[string]any{"entries": []any{ep1Entry()}}, props)
	entries := props["entries"]
	if entries.MaxItems == nil || *entries.MaxItems != engineering.MaxPlanEntries || entries.Items == nil {
		t.Fatalf("entries maxItems, items = %v, %+v; want %d entries", entries.MaxItems, entries.Items, engineering.MaxPlanEntries)
	}
	grade := entries.Items.Properties["target_grade"]
	if grade.Minimum == nil || *grade.Minimum != 1 || grade.Maximum == nil || *grade.Maximum != engineering.MaxGrade {
		t.Errorf("target_grade minimum, maximum = %v, %v; want 1, %d", grade.Minimum, grade.Maximum, engineering.MaxGrade)
	}
	var keys []string
	for k := range entries.Items.Properties {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	if want := []string{"blueprint", "engineer", "experimental_effect", "fitted_module", "label", "module_kind", "target_grade"}; !slices.Equal(keys, want) {
		t.Errorf("an entry's properties are %v, want %v", keys, want)
	}
	tool := listedTool(t, cs, engineeringPlan)
	if !strings.Contains(fmt.Sprint(asMap(t, tool.InputSchema)), "at most 40 characters") {
		t.Error("the schema does not say the most characters of a label")
	}

	var tooMany []any
	for range engineering.MaxPlanEntries + 1 {
		tooMany = append(tooMany, ep1Entry())
	}
	withGrade := func(g int) []any {
		e := ep1Entry()
		e["target_grade"] = g
		return []any{e}
	}
	longLabel := ep1Entry()
	longLabel["label"] = strings.Repeat("L", 41)
	for _, args := range []map[string]any{
		{"entries": tooMany}, {"entries": []any{}}, {}, {"entries": withGrade(0)}, {"entries": withGrade(engineering.MaxGrade + 1)},
		{"entries": []any{map[string]any{"target_grade": 5, "module_kind": "thrusters"}}},
		{"entries": []any{longLabel}},
	} {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: engineeringPlan, Arguments: args})
		if err == nil && !res.IsError {
			t.Errorf("the call %v was accepted", args)
		}
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// asMap decodes a schema into plain JSON values.
func asMap(t *testing.T, schema any) map[string]any {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

// TestEngineeringPlanDescriptionSaysHowItCounts checks that the description
// says how the tool counts and what it does not do.
func TestEngineeringPlanDescriptionSaysHowItCounts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{inputs: planInputsView()})
	d := strings.ToLower(listedTool(t, cs, engineeringPlan).Description)
	for name, wants := range map[string][]string{
		"rolls_rule":         {"5 - rank + grade", "at rank 5 grade 1 takes one roll and grade 5 five", "an experimental effect is one roll"},
		"full_path_and_note": {"full path", "every grade finished before the next is started", "move up one roll early", "early_move_note"},
		"engineer_assumed":   {"highest-ranked unlocked engineer who offers", "first by name", "engineer_assumed", "engineers_who_offer_it"},
		"grade_above_rank":   {"a grade above the player's rank with the engineer is counted at the lowest rank that allows it", "rank_must_rise_first says the rank must rise first; the totals leave out the rolls that raise it, as rank_rise_note then says."},
		"nothing_is_stored":  {"passed with each call", "nothing is stored"},
		"merc_coin":          {"merc coin", "not compared with anything the player holds", "cannot read it"},
		"ship_modules_only":  {"ship modules only", "not suits or hand weapons"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
		})
	}
}

// rankRiseNoteOf is rank_rise_note, word for word, for n grades marked.
func rankRiseNoteOf(n int) string {
	count := fmt.Sprintf("%d grades of this plan are", n)
	if n == 1 {
		count = "1 grade of this plan is"
	}
	return count + " marked rank_must_rise_first and counted at the grade's own rank: " +
		"rolls_total and materials leave out the rolls that raise the player's rank with the engineer to it. " +
		"The server has no rule for how a rank rises, so it gives no estimate of them: " +
		"the plan can take more rolls, and more materials, than the totals say."
}

// keptForPlanNoteOf is kept_for_plan_note, word for word, for n grades marked.
func keptForPlanNoteOf(n int) string {
	count := fmt.Sprintf("%d grades of the plan passed are", n)
	if n == 1 {
		count = "1 grade of the plan passed is"
	}
	return count + " marked rank_must_rise_first by engineering_plan: " +
		"what is kept for the plan leaves out the materials of the rolls that raise the player's rank with the engineer to it, " +
		"so the plan can need more of a material than is kept for it."
}

// TestRankRiseTexts holds the words of rank_rise_note, of rolls_total and of
// kept_for_plan_note: their schema texts and the notes themselves, which say
// what the totals leave out and that no estimate of it is given.
func TestRankRiseTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{inputs: planInputsView()})
	planSchema := listedTool(t, cs, engineeringPlan).OutputSchema
	tradeSchema := listedTool(t, cs, materialTrade).OutputSchema

	v := planInputsView()
	v.Engineers.Named = []commander.EngineerStanding{ranked(standing(felicityFarseer, commander.StageUnlocked, engineersListedAt), 3, engineersListedAt)}
	_, plan := planAnswer(t, v, ep1Entry())
	v.Materials.Held = tradeHoldings()
	_, trade := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), ep1Entry()))

	t.Run("rank_rise_note", func(t *testing.T) {
		want := "Present when a grade of the plan is marked rank_must_rise_first: rolls_total and materials then leave out the rolls " +
			"that raise the player's rank with the engineer, and no estimate of them is given."
		if got := schemaTextOf(t, planSchema, "rank_rise_note"); got != want {
			t.Errorf("the schema text =\n%q\nwant\n%q", got, want)
		}
		if plan["rank_rise_note"] != rankRiseNoteOf(2) {
			t.Errorf("the note =\n%q\nwant\n%q", plan["rank_rise_note"], rankRiseNoteOf(2))
		}
		if !strings.HasPrefix(rankRiseNoteOf(2), "2 grades of this plan are marked rank_must_rise_first") ||
			!strings.HasPrefix(rankRiseNoteOf(1), "1 grade of this plan is marked rank_must_rise_first") {
			t.Error("the note does not start with its count")
		}
	})

	t.Run("rolls_total", func(t *testing.T) {
		want := "Every roll of every entry, the experimental effects included, counted as the full path. " +
			"The rolls that raise a rank with an engineer are not among them, which rank_rise_note says when a grade is marked rank_must_rise_first. " +
			"Absent with entries."
		if got := schemaTextOf(t, planSchema, "rolls_total"); got != want {
			t.Errorf("the schema text =\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("kept_for_plan_note", func(t *testing.T) {
		want := "Present when a grade of the plan passed is one engineering_plan marks rank_must_rise_first: " +
			"what is kept for the plan then leaves out the materials of the rolls that raise the rank."
		if got := schemaTextOf(t, tradeSchema, "kept_for_plan_note"); got != want {
			t.Errorf("the schema text =\n%q\nwant\n%q", got, want)
		}
		if trade["kept_for_plan_note"] != keptForPlanNoteOf(2) {
			t.Errorf("the note =\n%q\nwant\n%q", trade["kept_for_plan_note"], keptForPlanNoteOf(2))
		}
	})

	// Neither note gives an estimate or says the plan takes more: each says
	// what is left out, and that the plan can take more.
	for _, text := range []string{rankRiseNoteOf(2), keptForPlanNoteOf(2)} {
		lower := strings.ToLower(text)
		for _, never := range []string{"about ", "roughly", "approximately", "at least", "will take", "takes more", "needs more"} {
			if strings.Contains(lower, never) {
				t.Errorf("%q says %q", text, never)
			}
		}
	}
}

// largestPlanEntries is the largest plan one call may make: the most entries,
// each on a different blueprint, from nothing to grade 5 with an
// experimental effect, each with a label of the most characters. Every
// blueprint of the tables that some engineer offers to grade 5 is tried with
// each effect of its kind of module, alone, and the entries whose answers
// are the longest are kept: their rows, their materials and their warnings,
// so rows in doubt, grades with no recipe and Merc Coin all count. With no engineer unlocked, every entry also lists who
// offers it.
func largestPlanEntries(t *testing.T, v commander.EngineeringInputsView) []any {
	t.Helper()
	cs, _ := connect(t, &fakeTracker{inputs: v})
	label := func(i int) string { return fmt.Sprintf("%s%02d", longText(38), i) }
	type pick struct {
		key   string
		entry map[string]any
		size  int
	}
	var picks []pick
	for _, g := range gamedata.ModuleGroups() {
		able := slices.ContainsFunc(gamedata.OffersFor(g), func(o gamedata.EngineerOffer) bool { return o.MaxGrade >= engineering.MaxGrade })
		effects := gamedata.EffectsFor(g)
		if !able || len(effects) == 0 {
			continue
		}
		for _, b := range gamedata.BlueprintsFor(g) {
			if b.TopGrade < engineering.MaxGrade {
				continue
			}
			best := pick{key: b.Key}
			for _, x := range effects {
				entry := map[string]any{
					"blueprint": b.Name, "target_grade": engineering.MaxGrade, "module_kind": g.Name(),
					"experimental_effect": x.Name, "label": label(0),
				}
				text, _ := mcptest.Answer(t, callTool(t, cs, engineeringPlan, map[string]any{"entries": []any{entry}}))
				if size := len(text); size > best.size {
					best.entry, best.size = entry, size
				}
			}
			if best.entry != nil {
				picks = append(picks, best)
			}
		}
	}
	slices.SortStableFunc(picks, func(a, b pick) int { return cmp.Compare(b.size, a.size) })
	var entries []any
	seen := map[string]bool{}
	for _, p := range picks {
		if len(entries) == engineering.MaxPlanEntries {
			break
		}
		if seen[p.key] {
			continue
		}
		seen[p.key] = true
		p.entry["label"] = label(len(entries))
		entries = append(entries, p.entry)
	}
	if len(entries) != engineering.MaxPlanEntries {
		t.Fatalf("found %d blueprints for the largest plan, want %d", len(entries), engineering.MaxPlanEntries)
	}
	return entries
}

// largestEngineeringPlan is the largest plan's answer, with every warning its
// view can carry given: not those of a side file or of the loadout's own
// figures, which EngineeringInputs never gives. The player's progress with
// the engineers is not known, so no engineer is unlocked, not_known names it
// with its longest why, and each entry's note on the engineer is its longest.
func largestEngineeringPlan(t *testing.T) {
	v := planInputsView()
	v.Engineers = commander.Engineers{Known: commander.BeyondLookBack}
	v.LoginArriving = true
	v.Warnings = largestPlanWarnings()
	text, got := planAnswer(t, v, largestPlanEntries(t, v)...)
	rows := rowsOf(t, got, "entries")
	if len(rows) != engineering.MaxPlanEntries {
		t.Fatalf("the answer has %d entries, want %d", len(rows), engineering.MaxPlanEntries)
	}
	for _, r := range rows {
		if len(rowsOf(t, r, "grades")) != engineering.MaxGrade || r["experimental_effect"] == nil || r["engineers_who_offer_it"] == nil {
			t.Fatalf("an entry is not the largest: %v", r)
		}
	}
	// Every grade is marked, so the note is given, with the largest count.
	if got["rank_rise_note"] != rankRiseNoteOf(engineering.MaxPlanEntries*engineering.MaxGrade) {
		t.Fatalf("rank_rise_note = %v, want the note of every grade", got["rank_rise_note"])
	}
	fitsBudget(t, text)

	// The same plan for a ship in storage, named by its id, every text of
	// the ship long: ship, loadout_as_of and ship_in_storage are added.
	long := longText(60)
	v.Whose = commander.ShipInStorage
	v.Ship = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: long, TypeName: long,
		ID: commander.Some(commander.ShipID(1<<63 + 12345)), Name: commander.Some(long), Ident: commander.Some(long),
	}
	args := map[string]any{"ship_id": uint64(1<<63 + 12345), "entries": largestPlanEntries(t, v)}
	text, got = answerTo(t, &fakeTracker{shipInputs: v}, engineeringPlan, args)
	if got["ship"] == nil || got["loadout_as_of"] == nil || got["ship_in_storage"] != true || len(rowsOf(t, got, "entries")) != engineering.MaxPlanEntries {
		t.Fatalf("the plan for a ship in storage is not the largest")
	}
	fitsBudget(t, text)
}

// engineeringPlanFields are the property paths engineering_plan may answer
// with.
var engineeringPlanFields = append([]string{
	"entries", "entries[]", "entries[].label", "entries[].module", "entries[].slot", "entries[].blueprint", "entries[].target_grade",
	"entries[].engineer", "entries[].engineer_assumed", "entries[].engineer_unlocked", "entries[].engineer_rank",
	"entries[].engineers_who_offer_it", "entries[].engineers_who_offer_it[]",
	"entries[].starts_at", "entries[].starts_at.grade", "entries[].starts_at.progress_percent", "entries[].starts_at.from",
	"entries[].grades", "entries[].grades[]", "entries[].grades[].grade", "entries[].grades[].rolls", "entries[].grades[].rank_must_rise_first",
	"entries[].grades[].materials", "entries[].grades[].materials[]", "entries[].grades[].materials[].name", "entries[].grades[].materials[].count",
	"entries[].grades[].merc_coin", "entries[].grades[].recipe_not_known",
	"entries[].experimental_effect", "entries[].experimental_effect.name", "entries[].experimental_effect.rolls", "entries[].experimental_effect.already_applied",
	"entries[].experimental_effect.materials", "entries[].experimental_effect.materials[]", "entries[].experimental_effect.materials[].name",
	"entries[].experimental_effect.materials[].count", "entries[].experimental_effect.recipe_not_known",
	"entries[].rolls", "entries[].notes", "entries[].notes[]",
	"materials", "materials[]", "materials[].name", "materials[].symbol", "materials[].category", "materials[].grade", "materials[].need",
	"materials[].held", "materials[].shortfall", "materials[].cap", "materials[].need_above_cap", "materials[].used_by", "materials[].used_by[]",
	"rolls_total", "merc_coin_total", "kinds_short", "holdings_as_of", "changes_since_list", "early_move_note", "rank_rise_note",
	"ship", "ship.type", "ship.type_code", "ship.name", "ship.ident", "ship.id", "loadout_as_of", "ship_in_storage",
}, envelopeFields...)

// onlyListedEngineeringPlan fills the inputs with a marker in every text the
// tool could show, and checks that the answer holds only engineering_plan's
// fields, each marker only where its field goes, and nothing of the ship, the
// journal's names or the engineering in place that the answer does not show.
func onlyListedEngineeringPlan(t *testing.T) {
	v := planInputsView()
	v.Ship = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "M-shiptypecode", TypeName: "M-shiptypename",
		ID: commander.Some(commander.ShipID(9301)), Name: commander.Some("M-shipname"), Ident: commander.Some("M-shipident"),
	}
	drive := &v.Loadout.Modules[1]
	drive.Slot, drive.Code, drive.Module.Name = "M-slotname", "M-fittedcode", "M-modname"
	e := engineered("M-blueprint", 5, 0.5, commander.Modifier{Label: "M-label", Value: commander.Some(1.0), ValueStr: commander.Some("M-valuetext")})
	e.Engineer, e.Effect, e.EffectName = commander.Some("M-engineer"), commander.Some("M-effectcode"), commander.Some("M-effectname")
	drive.Engineering = e
	// Felicity Farseer at rank 3, so the drive's grades 4 and 5 are above
	// the rank and the answer has its note.
	v.Engineers.Named[0] = ranked(standing(felicityFarseer, commander.StageUnlocked, engineersListedAt), 3, engineersListedAt)
	for i := range v.Engineers.Named {
		v.Engineers.Named[i].Name = commander.Some("M-journalname")
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()

	entry := ep1Entry()
	entry["fitted_module"], entry["label"] = "M-slotname", "M-entrylabel"
	text, got := planAnswer(t, v, entry, map[string]any{"blueprint": "Dirty Drive Tuning", "target_grade": 2, "module_kind": "thrusters"})
	onlyListed(t, text, got, engineeringPlanFields, map[string]string{
		"M-slotname": "entries[].slot", "M-modname": "entries[].module",
	})
	// The label is the entry's, and names it where a material is used.
	for path, value := range leaves(got, "") {
		if s, ok := value.(string); ok && strings.Contains(s, "M-entrylabel") && path != "entries[].label" && path != "materials[].used_by[]" {
			t.Errorf("%s holds the label", path)
		}
	}
	for _, hidden := range []string{"M-shiptypecode", "M-shiptypename", "M-shipname", "M-shipident", "M-fittedcode", "M-blueprint",
		"M-label", "M-valuetext", "M-engineer", "M-effectcode", "M-effectname", "M-journalname"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}
	if !strings.Contains(fmt.Sprint(got["entries"]), "M-entrylabel") || !strings.Contains(fmt.Sprint(got["materials"]), "M-entrylabel") {
		t.Error("the label is not in entries and in used_by: the test no longer reaches them")
	}
	if _, ok := got["rank_rise_note"]; !ok {
		t.Error("the answer has no rank_rise_note: the test no longer reaches it")
	}

	// With ship_id, the ship is shown, each text only where its field goes.
	v.Whose = commander.ShipInStorage
	args := map[string]any{"ship_id": 9301, "entries": []any{entry}}
	text, got = answerTo(t, &fakeTracker{shipInputs: v}, engineeringPlan, args)
	onlyListed(t, text, got, engineeringPlanFields, map[string]string{
		"M-slotname": "entries[].slot", "M-modname": "entries[].module",
		"M-shiptypecode": "ship.type_code", "M-shiptypename": "ship.type", "M-shipname": "ship.name", "M-shipident": "ship.ident",
	})
	if got["loadout_as_of"] == nil || got["ship_in_storage"] != true {
		t.Error("the answer has no loadout_as_of or ship_in_storage: the test no longer reaches them")
	}
}
