package statetools_test

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"maps"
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
// text and decoded. It fails the test when a plan's estimates, its note and
// what it says to do first do not agree.
func planAnswer(t *testing.T, v commander.EngineeringInputsView, entries ...any) (string, map[string]any) {
	t.Helper()
	text, got := answerTo(t, &fakeTracker{inputs: v}, engineeringPlan, map[string]any{"entries": entries})
	checkEstimates(t, got)
	return text, got
}

// checkEstimates checks what holds of every answer of engineering_plan: the
// plan's estimate is true exactly when an entry's is, and rank_rise_note is
// given exactly then, with its words on marked grades exactly when one is
// marked; an entry with a marked grade is an estimate and gives exactly one of
// do_first and extra_rolls, and one with none marked gives neither. An answer
// with no plan has no estimate and no note.
func checkEstimates(t *testing.T, got map[string]any) {
	t.Helper()
	if _, planned := got["entries"]; !planned {
		if got["estimate"] != nil || got["rank_rise_note"] != nil {
			t.Errorf("estimate, rank_rise_note = %v, %v with no plan", got["estimate"], got["rank_rise_note"])
		}
		return
	}
	estimate := false
	for _, e := range rowsOf(t, got, "entries") {
		own, ok := e["estimate"].(bool)
		if !ok {
			t.Errorf("%v: estimate = %v, want true or false", e["label"], e["estimate"])
		}
		estimate = estimate || own
		marked := slices.Contains(fieldsOf(rowsOf(t, e, "grades"), "rank_must_rise_first"), any(true))
		first, extra := e["do_first"] != nil, e["extra_rolls"] != nil
		if marked && (!own || first == extra) || !marked && (first || extra) {
			t.Errorf("%v: a grade marked %v, estimate %v, do_first %v, extra_rolls %v", e["label"], marked, own, e["do_first"], e["extra_rolls"])
		}
	}
	if got["estimate"] != estimate {
		t.Errorf("the plan's estimate = %v, want %v, as its entries say", got["estimate"], estimate)
	}
	var want any
	if estimate {
		want = rankRiseNoteOf(markedGrades(t, got))
	}
	if got["rank_rise_note"] != want {
		t.Errorf("rank_rise_note = %v, want %v", got["rank_rise_note"], want)
	}
}

// markedGrades counts the grades of an answer marked rank_must_rise_first.
func markedGrades(t *testing.T, got map[string]any) int {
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

// withFarseer returns v with Felicity Farseer alone unlocked, at rank; at rank
// 0 the journals give no rank with her.
func withFarseer(v commander.EngineeringInputsView, rank int) commander.EngineeringInputsView {
	s := standing(felicityFarseer, commander.StageUnlocked, engineersListedAt)
	if rank > 0 {
		s = ranked(s, rank, engineersListedAt)
	}
	v.Engineers.Named = []commander.EngineerStanding{s}
	return v
}

// withDrive returns v with its frame shift drive at a grade and progress of
// FSD_LongRange, with no experimental effect.
func withDrive(v commander.EngineeringInputsView, grade int, progress float64) commander.EngineeringInputsView {
	v.Loadout.Modules = slices.Clone(v.Loadout.Modules)
	v.Loadout.Modules[1].Engineering = engineered("FSD_LongRange", grade, progress)
	return v
}

// driveTo is an entry on the fitted frame shift drive, and kindTo one on a
// frame shift drive not fitted: Increased Range to a grade, with no effect.
func driveTo(grade int) map[string]any {
	return map[string]any{"blueprint": "Increased Range", "target_grade": grade, "fitted_module": "frame shift drive"}
}

func kindTo(grade int) map[string]any {
	return map[string]any{"blueprint": "Increased Range", "target_grade": grade, "module_kind": "frame shift drive"}
}

// rollsOf returns the rolls of an entry's grades.
func rollsOf(t *testing.T, e map[string]any) []int {
	t.Helper()
	return numbersOf(rowsOf(t, e, "grades"), "rolls")
}

// notesOf returns an entry's notes.
func notesOf(e map[string]any) []string {
	notes, _ := e["notes"].([]any)
	var out []string
	for _, n := range notes {
		out = append(out, n.(string))
	}
	return out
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

// recipeNeed is how many of a material a blueprint's grades take, with
// rolls[i] rolls of grade i+1.
func recipeNeed(b gamedata.Blueprint, symbol string, rolls []int) int {
	need := 0
	for i, n := range rolls {
		recipe, _ := b.Recipe(i + 1)
		for _, in := range recipe.Ingredients {
			if in.Material == symbol {
				need += in.Count * n
			}
		}
	}
	return need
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
		// The count starts at rank 1, so grade 3, a third done, waits for the
		// rank, and the rolls of grade 3 raise it to the next grades.
		if rise := fieldsOf(rowsOf(t, e, "grades"), "rank_must_rise_first"); fmt.Sprint(rise) != "[true false false]" {
			t.Errorf("rank_must_rise_first = %v, want grade 3 alone marked", rise)
		}
		if !slices.Equal(notesOf(e), []string{noneUnlockedNote(5), extraRollsNote("the engineer")}) {
			t.Errorf("notes = %q", notesOf(e))
		}
	})

	t.Run("rank_must_rise_first", func(t *testing.T) {
		// At rank 3, the rolls of the drive's grade 3 raise the rank, so
		// grades 4 and 5, above the rank, are not marked.
		_, got := planAnswer(t, withFarseer(planInputsView(), 3), ep1Entry())
		e := rowsOf(t, got, "entries")[0]
		if rise := fieldsOf(rowsOf(t, e, "grades"), "rank_must_rise_first"); fmt.Sprint(rise) != "[false false false]" {
			t.Errorf("rank_must_rise_first = %v, want none marked: the rolls of grade 3 raise the rank", rise)
		}
		if r := rollsOf(t, e); !slices.Equal(r, []int{4, 5, 5}) || e["engineer_rank"] != 3.0 {
			t.Errorf("rolls, engineer_rank = %v, %v; want 4, 5 and 5 from rank 3", r, e["engineer_rank"])
		}
		if notes := notesOf(e); notes != nil {
			t.Errorf("notes = %q, want none", notes)
		}
		// With grade 3 full, nothing before grade 4 raises the rank to it.
		_, got = planAnswer(t, withDrive(withFarseer(planInputsView(), 3), 3, 1), ep1Entry())
		if rise := fieldsOf(rowsOf(t, rowsOf(t, got, "entries")[0], "grades"), "rank_must_rise_first"); fmt.Sprint(rise) != "[true false]" {
			t.Errorf("rank_must_rise_first = %v, want grade 4 alone marked", rise)
		}
	})

	t.Run("two_entries_share_the_rank", func(t *testing.T) {
		// The first is counted from rank 3 to rank 5, the second at rank 5,
		// whether the second names the engineer or has her assumed.
		for _, named := range []bool{false, true} {
			second := kindTo(5)
			if named {
				second["engineer"] = "Felicity Farseer"
			}
			_, got := planAnswer(t, withFarseer(planInputsView(), 3), kindTo(5), second)
			rows := rowsOf(t, got, "entries")
			if a, b := rollsOf(t, rows[0]), rollsOf(t, rows[1]); !slices.Equal(a, []int{3, 4, 5, 5, 5}) || !slices.Equal(b, []int{1, 2, 3, 4, 5}) {
				t.Errorf("rolls = %v and %v, want 3, 4, 5, 5, 5 and 1 to 5", a, b)
			}
			if got["rolls_total"] != 37.0 || got["estimate"] != true || rows[0]["estimate"] != true || rows[1]["estimate"] != true || markedGrades(t, got) != 0 {
				t.Errorf("rolls_total, estimate = %v, %v with %d marked; want 37, an estimate in both entries, none marked", got["rolls_total"], got["estimate"], markedGrades(t, got))
			}
			// The rank now is said, not the one reached.
			if rows[1]["engineer_rank"] != 3.0 {
				t.Errorf("the second entry's engineer_rank = %v, want 3, the player's rank now", rows[1]["engineer_rank"])
			}
			// The materials follow the same count: 4, 6, 8, 9 and 10 rolls of
			// the grades over both entries.
			b := mustBlueprint(t, fsd, "Increased Range")
			recipe, _ := b.Recipe(1)
			first := rowWith(t, rowsOf(t, got, "materials"), "symbol", recipe.Ingredients[0].Material)
			if want := recipeNeed(b, recipe.Ingredients[0].Material, []int{4, 6, 8, 9, 10}); first["need"] != float64(want) {
				t.Errorf("%v: need %v, want %d", first["symbol"], first["need"], want)
			}
		}
	})

	t.Run("extra_rolls", func(t *testing.T) {
		_, got := planAnswer(t, withDrive(withFarseer(planInputsView(), 3), 3, 1), driveTo(5))
		e := rowsOf(t, got, "entries")[0]
		sameJSON(t, "extra_rolls", e["extra_rolls"], []any{map[string]any{"grade": 3, "rolls": 3}})
		// They are in no total.
		if r := rollsOf(t, e); !slices.Equal(r, []int{5, 5}) || e["rolls"] != 10.0 || got["rolls_total"] != 10.0 {
			t.Errorf("rolls = %v, %v in the entry and %v in all; want 5 and 5, 10 and 10", r, e["rolls"], got["rolls_total"])
		}
		if !slices.Equal(notesOf(e), []string{extraRollsNote("Felicity Farseer")}) {
			t.Errorf("notes = %q, want the one on the extra rolls", notesOf(e))
		}
		// Four ranks to raise, lowest first; and part of a rank's rolls.
		_, got = planAnswer(t, withDrive(withFarseer(planInputsView(), 1), 4, 1), driveTo(5))
		sameJSON(t, "extra_rolls from rank 1", rowsOf(t, got, "entries")[0]["extra_rolls"], []any{
			map[string]any{"grade": 1, "rolls": 3}, map[string]any{"grade": 2, "rolls": 3}, map[string]any{"grade": 3, "rolls": 3}, map[string]any{"grade": 4, "rolls": 3},
		})
		_, got = planAnswer(t, withDrive(withFarseer(planInputsView(), 4), 4, 0.6), driveTo(5))
		sameJSON(t, "extra_rolls beside the entry's own", rowsOf(t, got, "entries")[0]["extra_rolls"], []any{map[string]any{"grade": 4, "rolls": 1}})
	})

	t.Run("do_first", func(t *testing.T) {
		v := withDrive(withFarseer(planInputsView(), 3), 3, 1)
		_, got := planAnswer(t, v, driveTo(5), kindTo(3))
		rows := rowsOf(t, got, "entries")
		if rows[0]["do_first"] != rows[1]["label"] || rows[0]["do_first"] != "Entry 2: Frame Shift Drive" {
			t.Errorf("do_first = %v, want the second entry's label, %v", rows[0]["do_first"], rows[1]["label"])
		}
		if !slices.Equal(notesOf(rows[0]), []string{doFirstNote("Entry 2: Frame Shift Drive", "Felicity Farseer")}) || notesOf(rows[1]) != nil {
			t.Errorf("notes = %q and %q, want the first to name the entry to do before it", notesOf(rows[0]), notesOf(rows[1]))
		}
		if got["rolls_total"] != 16.0 {
			t.Errorf("rolls_total = %v, want 16, in the order given", got["rolls_total"])
		}
		// Called again in that order, nothing is marked. A label given is the
		// one named.
		_, got = planAnswer(t, v, kindTo(3), driveTo(5))
		if markedGrades(t, got) != 0 || got["rolls_total"] != 22.0 {
			t.Errorf("the other way round, %d grades marked and %v rolls; want none and 22", markedGrades(t, got), got["rolls_total"])
		}
		spare := kindTo(3)
		spare["label"] = "Spare drive"
		_, got = planAnswer(t, v, driveTo(5), spare)
		if first := rowsOf(t, got, "entries")[0]["do_first"]; first != "Spare drive" {
			t.Errorf("do_first = %v, want the label given", first)
		}
	})

	t.Run("exact_when_no_rise_affects_it", func(t *testing.T) {
		done := withDrive(planInputsView(), 5, 1)
		done.Engineers = commander.Engineers{Known: commander.NotInJournals}
		for name, c := range map[string]struct {
			v     commander.EngineeringInputsView
			entry map[string]any
			rolls float64
			notes []string
		}{
			"every engineer at rank 5":             {planInputsView(), ep1Entry(), 12, nil},
			"a rise after which nothing is rolled": {withFarseer(planInputsView(), 3), kindTo(3), 12, nil},
			// Whatever is known of the ranks; the note speaks of no count.
			"the effect alone": {done, ep1Entry(), 1, []string{
				"The module already has this blueprint at grade 5 or above, finished, so the blueprint takes no more rolls.",
				"The player's progress with the engineers is not known, so none is assumed: engineers_who_offer_it lists who offers this to grade 5.",
			}},
		} {
			_, got := planAnswer(t, c.v, c.entry)
			e := rowsOf(t, got, "entries")[0]
			if got["estimate"] != false || got["rolls_total"] != c.rolls || got["rank_rise_note"] != nil {
				t.Errorf("%s: estimate, rolls_total, rank_rise_note = %v, %v, %v; want false, %v and none", name, got["estimate"], got["rolls_total"], got["rank_rise_note"], c.rolls)
			}
			if !slices.Equal(notesOf(e), c.notes) {
				t.Errorf("%s: notes = %q, want %q", name, notesOf(e), c.notes)
			}
		}
	})

	t.Run("engineer_not_unlocked", func(t *testing.T) {
		entry := kindTo(2)
		entry["engineer"] = "Elvira Martuuk"
		_, got := planAnswer(t, planInputsView(), entry)
		e := rowsOf(t, got, "entries")[0]
		if _, ok := e["engineer_rank"]; ok || e["engineer"] != "Elvira Martuuk" || e["engineer_unlocked"] != false || e["engineers_who_offer_it"] != nil {
			t.Errorf("the entry = %v, want Elvira Martuuk, not unlocked, with no rank", e)
		}
		if r := rollsOf(t, e); !slices.Equal(r, []int{5, 5}) || e["estimate"] != true {
			t.Errorf("rolls, estimate = %v, %v; want 5 and 5, an estimate", r, e["estimate"])
		}
		if !slices.Equal(notesOf(e), []string{notUnlockedNote("Elvira Martuuk")}) {
			t.Errorf("notes = %q", notesOf(e))
		}
	})

	t.Run("no_rank_given", func(t *testing.T) {
		_, got := planAnswer(t, withFarseer(planInputsView(), 0), kindTo(1))
		e := rowsOf(t, got, "entries")[0]
		if rank, ok := e["engineer_rank"]; ok || e["engineer"] != "Felicity Farseer" || e["engineer_unlocked"] != true || e["estimate"] != true {
			t.Errorf("the entry = %v with rank %v, want Felicity Farseer, unlocked, with no rank, and an estimate", e, rank)
		}
		if !slices.Equal(notesOf(e), []string{noRankNote("Felicity Farseer")}) {
			t.Errorf("notes = %q", notesOf(e))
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

	// planAnswer checks the note's words and that it is given exactly with an
	// estimate; these check when each is.
	t.Run("rank_rise_note", func(t *testing.T) {
		_, got := planAnswer(t, withFarseer(planInputsView(), 3), ep1Entry())
		if got["rank_rise_note"] != rankRiseNoteOf(0) || got["estimate"] != true {
			t.Errorf("rank_rise_note, estimate = %q, %v; want the note of a plan with no grade marked", got["rank_rise_note"], got["estimate"])
		}
		// 4, 5 and 5 rolls and the effect's one.
		if got["rolls_total"] != 15.0 {
			t.Errorf("rolls_total = %v, want 15, the rolls of the grades and the effect", got["rolls_total"])
		}
	})

	t.Run("rank_rise_note_of_one_grade", func(t *testing.T) {
		_, got := planAnswer(t, withDrive(withFarseer(planInputsView(), 3), 3, 1), ep1Entry())
		if got["rank_rise_note"] != rankRiseNoteOf(1) || markedGrades(t, got) != 1 {
			t.Errorf("rank_rise_note = %q with %d grades marked; want the note that says what a mark is", got["rank_rise_note"], markedGrades(t, got))
		}
	})

	t.Run("no_rank_rise_note", func(t *testing.T) {
		_, got := planAnswer(t, planInputsView(), ep1Entry())
		if note, ok := got["rank_rise_note"]; ok {
			t.Errorf("rank_rise_note = %q; want none, every engineer is at rank 5", note)
		}
		// A plan whose only rise changes no count has none either.
		_, got = planAnswer(t, withFarseer(planInputsView(), 3), kindTo(3))
		if note, ok := got["rank_rise_note"]; ok {
			t.Errorf("rank_rise_note = %q for a count no rise changes", note)
		}
	})

	t.Run("rank_rise_note_when_progress_is_not_known", func(t *testing.T) {
		// The count of EP1's entry then starts at rank 1, below grade 3, where
		// the drive stands: that grade is marked, and its rolls raise the rank
		// for the next.
		v := planInputsView()
		v.Engineers = commander.Engineers{Known: commander.NotInJournals}
		_, got := planAnswer(t, v, ep1Entry())
		if got["rank_rise_note"] != rankRiseNoteOf(1) || markedGrades(t, got) != 1 {
			t.Errorf("rank_rise_note = %q with %d grades marked; want the note with 1", got["rank_rise_note"], markedGrades(t, got))
		}
		sameJSON(t, "extra_rolls", rowsOf(t, got, "entries")[0]["extra_rolls"], []any{map[string]any{"grade": 1, "rolls": 3}, map[string]any{"grade": 2, "rolls": 3}})
		// Every plan with a grade to do is an estimate then, grade 1 alone too.
		_, got = planAnswer(t, v, kindTo(1))
		if got["rank_rise_note"] != rankRiseNoteOf(0) || got["estimate"] != true || got["rolls_total"] != 5.0 {
			t.Errorf("rank_rise_note, estimate, rolls_total = %q, %v, %v; want the note, true and 5", got["rank_rise_note"], got["estimate"], got["rolls_total"])
		}
		notKnownEntry(t, got, "engineer_progress")
	})

	t.Run("loadout_not_known", func(t *testing.T) {
		v := planInputsView()
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got := planAnswer(t, v, ep1Entry())
		for _, k := range []string{"entries", "materials", "rolls_total", "estimate", "kinds_short", "early_move_note", "rank_rise_note", "holdings_as_of"} {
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
		if !slices.Equal(notesOf(e), []string{noneAssumedNote(5), extraRollsNote("the engineer")}) {
			t.Errorf("notes = %q, want that none is assumed, and none that says as a fact that no engineer is unlocked", notesOf(e))
		}
		notKnownEntry(t, got, "engineer_progress")

		// An engineer named is counted from rank 1, and the note says that the
		// progress is not known rather than that the engineer is not unlocked.
		named := ep1Entry()
		named["engineer"] = "Felicity Farseer"
		_, got = planAnswer(t, v, named)
		e = rowsOf(t, got, "entries")[0]
		if !slices.Equal(notesOf(e), []string{progressNotKnownNote("Felicity Farseer"), extraRollsNote("Felicity Farseer")}) {
			t.Errorf("notes = %q, want that the progress is not known, and none that says as a fact that she is not unlocked", notesOf(e))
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

// The entry notes on the rank, word for word: X is the engineer.
func noneAssumedNote(grade int) string {
	return fmt.Sprintf("The player's progress with the engineers is not known, so none is assumed: engineers_who_offer_it lists who offers this to grade %d. "+
		"Its rolls are counted from rank 1 and apart from the other entries, and can be far fewer at the player's real rank.", grade)
}

func noneUnlockedNote(grade int) string {
	return fmt.Sprintf("No engineer who offers this to grade %d is unlocked: unlock one of engineers_who_offer_it. "+
		"Its rolls are counted from rank 1 and apart from the other entries; name an engineer to count the rolls with them together.", grade)
}

func progressNotKnownNote(x string) string {
	return "The player's progress with the engineers is not known, so the count with " + x + " starts at rank 1, " +
		"and the rolls can be far fewer at the player's real rank."
}

func notUnlockedNote(x string) string {
	return x + " is not unlocked, so the count with " + x + " starts at rank 1."
}

func noRankNote(x string) string {
	return "The journals give no rank with " + x + ", so the count starts at rank 1, and the rolls can be far fewer at the player's real rank."
}

func doFirstNote(label, x string) string {
	return `Do "` + label + `" before this entry: with its rolls made first, the rank with ` + x + " reaches the grades marked rank_must_rise_first. " +
		"The counts here are for the order given; call again with the entries in that order for its counts."
}

func extraRollsNote(x string) string {
	return "The rolls before a grade marked rank_must_rise_first do not raise the rank with " + x + " to it: " +
		"extra_rolls lists the further rolls that would, to make first on another module, and no total counts them."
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

// planMercCoinSentence is what the description says of Merc Coin, word for
// word.
const planMercCoinSentence = "Merc Coin, the cost of 2026's blueprints, is not compared with MercCoins_Current of career_statistics, which Frontier does not document. "

// TestEngineeringPlanDescriptionSaysHowItCounts checks that the description
// says how the tool counts and what it does not do.
func TestEngineeringPlanDescriptionSaysHowItCounts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{inputs: planInputsView()})
	tool := listedTool(t, cs, engineeringPlan)
	d := strings.ToLower(tool.Description)
	for name, wants := range map[string][]string{
		"rolls_rule":         {"5 - rank + grade", "at rank 5 grade 1 takes one roll and grade 5 five", "an experimental effect is one roll"},
		"full_path_and_note": {"full path", "every grade finished before the next is started", "move up one roll early", "early_move_note"},
		"engineer_assumed":   {"highest-ranked unlocked engineer who offers", "first by name", "engineers_who_offer_it"},
		"rank_rises": {
			"the count lets the rank rise by one on the third roll of the grade equal to it, the rolls with one engineer taken together over the entries in the order given, " +
				"and starts at rank 1 where the server knows no rank. estimate marks a count that rests on this, and rank_rise_note explains it. " +
				"rank_must_rise_first marks a grade the rolls before it do not raise the rank to: " +
				"do_first names the entry to do before it, or extra_rolls the rolls to make on another module, which no total counts. ",
		},
		"nothing_is_stored": {"passed with each call", "nothing is stored"},
		"merc_coin":         {strings.ToLower(planMercCoinSentence)},
		"ship_modules_only": {"ship modules only", "not suits or hand weapons"},
	} {
		t.Run(name, func(t *testing.T) {
			for _, want := range wants {
				if !strings.Contains(d, want) {
					t.Errorf("description does not say %q", want)
				}
			}
			if name != "merc_coin" {
				return
			}
			// The text of merc_coin_total says the same, and none still says
			// that the server cannot read what the player holds.
			text := schemaTextAt(t, tool.OutputSchema, "merc_coin_total")
			if want := "The Merc Coin every grade planned costs, in all. Present only when above 0. " +
				"It is not compared with what the player holds: career_statistics gives the game's figure MercCoins_Current, " +
				"as of the last login, which Frontier does not document."; text != want {
				t.Errorf("the text of merc_coin_total = %q, want %q", text, want)
			}
			if strings.Contains(d+strings.ToLower(text), "server cannot read") {
				t.Error("a text still says that the server cannot read the player's Merc Coin")
			}
		})
	}
}

// rankRiseNoteOf is rank_rise_note, word for word, for n grades marked.
func rankRiseNoteOf(n int) string {
	note := "The totals of this plan are an estimate, and so are the counts of each entry whose estimate is true. " +
		"The player's rank with an engineer is counted as rising by one on the third roll of the grade equal to it, " +
		"the rolls with one engineer counted together over the entries in the order given, and from rank 1 where the server knows no rank. " +
		"A roll of a lower grade and an experimental effect are counted as raising nothing. " +
		"That rule is the server's own: in the journals it was measured on, no rank took more than three such rolls to rise. " +
		"The player's rank can be higher than counted, or rise sooner, by rolls already made or by other work for the engineer, " +
		"and the plan can then take fewer rolls and materials. " +
		"By the players' reading, a roll at a remote workshop, from a pinned blueprint, raises no rank."
	if n == 0 {
		return note
	}
	return note + " A grade marked rank_must_rise_first waits for a rank that the rolls before it do not reach: " +
		"its entry names in do_first the entry to do before it, or lists in extra_rolls the rolls to make on another module, which the totals leave out. " +
		"engineers, asked for an engineer by name, says what else raises the rank."
}

// keptForPlanNoteOf is kept_for_plan_note, word for word, for n grades marked.
func keptForPlanNoteOf(n int) string {
	note := "What is kept for the plan is an estimate, counted as engineering_plan counts it: " +
		"the player's rank with an engineer rises along the plan, and starts at 1 where the server knows no rank. The plan can need less than is kept."
	switch n {
	case 0:
		return note
	case 1:
		return note + " It can also need more: engineering_plan marks 1 grade of it rank_must_rise_first, and says there what to do first."
	}
	return note + fmt.Sprintf(" It can also need more: engineering_plan marks %d grades of it rank_must_rise_first, and says there what to do first.", n)
}

// TestRankRiseTexts holds the words of every text on the rank rising along a
// plan: the schema texts, the notes of the plan, of its entries and of a
// trade; that each states engineering's rule, and that none calls it the
// game's or gives a count it does not know.
func TestRankRiseTexts(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{inputs: planInputsView()})
	planTool := listedTool(t, cs, engineeringPlan)
	tradeSchema := listedTool(t, cs, materialTrade).OutputSchema

	// texts are every schema text on the rank, by its path.
	texts := map[string]string{}
	wantText := func(t *testing.T, want string, path ...string) {
		t.Helper()
		got := schemaTextOf(t, planTool.OutputSchema, path...)
		texts[strings.Join(path, ".")] = got
		if got != want {
			t.Errorf("the schema text of %v =\n%q\nwant\n%q", path, got, want)
		}
	}

	t.Run("rank_rise_note", func(t *testing.T) {
		wantText(t, "Present exactly when estimate is true: how the rank with an engineer is counted, "+
			"and what can make the plan take fewer rolls and materials, or other rolls first.", "rank_rise_note")
		// With no grade marked, and with one.
		_, got := planAnswer(t, withFarseer(planInputsView(), 3), kindTo(5))
		if got["rank_rise_note"] != rankRiseNoteOf(0) {
			t.Errorf("the note =\n%q\nwant\n%q", got["rank_rise_note"], rankRiseNoteOf(0))
		}
		_, got = planAnswer(t, withDrive(withFarseer(planInputsView(), 3), 3, 1), driveTo(5))
		if got["rank_rise_note"] != rankRiseNoteOf(1) {
			t.Errorf("the note =\n%q\nwant\n%q", got["rank_rise_note"], rankRiseNoteOf(1))
		}
	})

	t.Run("rolls_total", func(t *testing.T) {
		wantText(t, "Every roll of every entry, the experimental effects included, counted as the full path: an estimate when estimate is true, "+
			"and an exact count at the ranks the player has now otherwise. The rolls of an entry's extra_rolls are not among them. Absent with entries.", "rolls_total")
	})

	t.Run("estimate", func(t *testing.T) {
		wantText(t, "True when the estimate of an entry is true: the totals are then an estimate, and rank_rise_note says how they are counted. Absent with entries.", "estimate")
		wantText(t, "True when the entry's rolls depend on the player's rank with the engineer rising, or are counted from rank 1 because the server knows no rank of the player's. "+
			"False when they are an exact count.", "entries", "[]", "estimate")
		wantText(t, "The player's rank with engineer now, 1 to 5; the count can let it rise along the plan. "+
			"Absent when engineer is not unlocked or the journals give no rank.", "entries", "[]", "engineer_rank")
	})

	t.Run("rank_must_rise_first", func(t *testing.T) {
		wantText(t, "True when the player's rank with the engineer, raised by the plan's rolls before this grade, is still below the grade: "+
			"the grade is counted as if the rank had just risen to it, and do_first or extra_rolls of the entry says what raises it. "+
			"Where the server knows no rank the count starts at rank 1, so the mark may not hold for the player.", "entries", "[]", "grades", "[]", "rank_must_rise_first")
	})

	t.Run("extra_rolls_and_do_first", func(t *testing.T) {
		wantText(t, "The label of the entry to do before this one: with its rolls made first, the rank reaches the grades marked rank_must_rise_first. "+
			"The counts are for the order given; call again with that entry before this one for the counts of that order. "+
			"Present only when a grade is marked and a later entry with the same engineer raises the rank enough.", "entries", "[]", "do_first")
		wantText(t, "The further rolls that raise the rank to the grades marked rank_must_rise_first, at most: rolls to make first, with this engineer, "+
			"on another module that stands at the grade given. They are not in rolls, rolls_total or materials. "+
			"Present only when a grade is marked and do_first is absent.", "entries", "[]", "extra_rolls")
		wantText(t, "The grade to roll, equal to the rank it raises.", "entries", "[]", "extra_rolls", "[]", "grade")
		wantText(t, "How many more rolls of that grade raise the rank by one, at most: 1 to 3.", "entries", "[]", "extra_rolls", "[]", "rolls")
	})

	t.Run("kept_for_plan_note", func(t *testing.T) {
		want := "Present when the plan passed is an estimate, as engineering_plan says in estimate: what is kept for the plan is then an estimate too."
		got := schemaTextOf(t, tradeSchema, "kept_for_plan_note")
		texts["kept_for_plan_note"] = got
		if got != want {
			t.Errorf("the schema text =\n%q\nwant\n%q", got, want)
		}
		v := withFarseer(tradeInputsView(), 3)
		_, trade := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), ep1Entry()))
		if trade["kept_for_plan_note"] != keptForPlanNoteOf(0) {
			t.Errorf("the note =\n%q\nwant\n%q", trade["kept_for_plan_note"], keptForPlanNoteOf(0))
		}
	})

	t.Run("entry_notes", func(t *testing.T) {
		notKnown := planInputsView()
		notKnown.Engineers = commander.Engineers{Known: commander.NotInJournals}
		none := planInputsView()
		none.Engineers.Named = nil
		full := withDrive(withFarseer(planInputsView(), 3), 3, 1)
		byFarseer := func(e map[string]any) map[string]any {
			e["engineer"] = "Felicity Farseer"
			return e
		}
		const x = "Felicity Farseer"
		for name, c := range map[string]struct {
			v       commander.EngineeringInputsView
			entries []any
			want    []string
		}{
			"no engineer, progress not known":      {notKnown, []any{kindTo(5)}, []string{noneAssumedNote(5)}},
			"no engineer, progress known":          {none, []any{kindTo(4)}, []string{noneUnlockedNote(4)}},
			"named, progress not known":            {notKnown, []any{byFarseer(kindTo(5))}, []string{progressNotKnownNote(x)}},
			"named, not unlocked":                  {none, []any{byFarseer(kindTo(5))}, []string{notUnlockedNote(x)}},
			"unlocked, no rank given":              {withFarseer(planInputsView(), 0), []any{kindTo(5)}, []string{noRankNote(x)}},
			"a grade marked, an entry to do first": {full, []any{driveTo(5), kindTo(3)}, []string{doFirstNote("Entry 2: Frame Shift Drive", x)}},
			"a grade marked, extra rolls":          {full, []any{driveTo(5)}, []string{extraRollsNote(x)}},
			"no rank and a grade marked": {
				withDrive(withFarseer(planInputsView(), 0), 3, 1), []any{driveTo(5)}, []string{noRankNote(x), extraRollsNote(x)}},
			"a known rank, nothing marked": {withFarseer(planInputsView(), 1), []any{kindTo(5)}, nil},
		} {
			_, got := planAnswer(t, c.v, c.entries...)
			if notes := notesOf(rowsOf(t, got, "entries")[0]); !slices.Equal(notes, c.want) {
				t.Errorf("%s: notes =\n%q\nwant\n%q", name, notes, c.want)
			}
		}

		// With no grade to do, no note speaks of a count.
		const done = "The module already has this blueprint at grade 5 or above, finished, so the blueprint takes no more rolls."
		for name, c := range map[string]struct {
			v     commander.EngineeringInputsView
			entry map[string]any
			want  []string
		}{
			"no engineer, progress known": {none, driveTo(5), []string{done, "No engineer who offers this to grade 5 is unlocked: unlock one of engineers_who_offer_it."}},
			"no engineer, progress not known": {notKnown, driveTo(5), []string{done,
				"The player's progress with the engineers is not known, so none is assumed: engineers_who_offer_it lists who offers this to grade 5."}},
			"named, progress not known": {notKnown, byFarseer(driveTo(5)), []string{done}},
			"named, not unlocked":       {none, byFarseer(driveTo(5)), []string{done}},
			"unlocked, no rank given":   {withFarseer(planInputsView(), 0), driveTo(5), []string{done}},
		} {
			_, got := planAnswer(t, withDrive(c.v, 5, 1), c.entry)
			if notes := notesOf(rowsOf(t, got, "entries")[0]); !slices.Equal(notes, c.want) {
				t.Errorf("nothing to do, %s: notes =\n%q\nwant\n%q", name, notes, c.want)
			}
		}
	})

	t.Run("third_is_the_rule", func(t *testing.T) {
		// The texts write the rule's figure out; it is engineering's.
		if engineering.RankRiseRolls != 3 {
			t.Fatalf("engineering raises a rank on roll %d of its grade; the texts say the third", engineering.RankRiseRolls)
		}
		for what, c := range map[string]struct{ text, want string }{
			"the description":     {planTool.Description, "third roll of the grade equal to it"},
			"rank_rise_note":      {rankRiseNoteOf(0), "third roll of the grade equal to it"},
			"what was measured":   {rankRiseNoteOf(0), "no rank took more than three such rolls"},
			"extra_rolls[].rolls": {texts["entries.[].extra_rolls.[].rolls"], "at most: 1 to 3"},
		} {
			if !strings.Contains(c.text, c.want) {
				t.Errorf("%s does not say %q: %q", what, c.want, c.text)
			}
		}
	})

	t.Run("never_the_games_rule", func(t *testing.T) {
		all := maps.Clone(texts)
		// The sentence on Merc Coin says nothing of the rank, and is the one
		// that may name Frontier: it is cut out whole, and the rest is held.
		before, after, ok := strings.Cut(planTool.Description, planMercCoinSentence)
		if !ok {
			t.Error("the description lacks its sentence on Merc Coin")
		}
		all["description"] = before + after
		all["the note"], all["the trade's note"] = rankRiseNoteOf(1), keptForPlanNoteOf(2)
		for i, note := range []string{
			noneAssumedNote(5), noneUnlockedNote(5), progressNotKnownNote("X"), notUnlockedNote("X"), noRankNote("X"), doFirstNote("L", "X"), extraRollsNote("X"),
		} {
			all[fmt.Sprintf("entry note %d", i+1)] = note
		}
		if !strings.Contains(rankRiseNoteOf(0), "That rule is the server's own") {
			t.Error("the note does not say whose rule it is")
		}
		for what, text := range all {
			lower := strings.ToLower(text)
			for _, never := range []string{
				"game's rule", "the game raises", "the game counts", "frontier", // the rule is the server's own
				"roughly", "approximately", "at least", "will take", // nothing measured says so
				"lowest rank that allows", "own rank", "leave out the rolls that raise", // the meaning a mark had before
			} {
				if strings.Contains(lower, never) {
					t.Errorf("%s says %q: %q", what, never, text)
				}
			}
		}
	})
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
// with its longest why, and each entry has a note on the engineer. Room is added
// for what only an entry that starts part-way has: see roomForMarks.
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
	// Every entry starts from nothing, so none has a marked grade: the note is
	// given without its last part.
	if got["rank_rise_note"] != rankRiseNoteOf(0) {
		t.Fatalf("rank_rise_note = %v, want the note of an estimate", got["rank_rise_note"])
	}
	room := strings.Repeat("W", roomForMarks(t))
	fitsBudget(t, text+room)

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
	fitsBudget(t, text+room)
}

// roomForMarks is how much longer the largest plan's answer would be if every
// entry had a marked grade, which only an entry that starts part-way has: each
// with do_first of the longest label and extra_rolls of four rows, though an
// entry gives one of them; with every note an entry can have beside the one of
// the plan's, each at its longest; and with rank_rise_note whole.
func roomForMarks(t *testing.T) int {
	t.Helper()
	size := func(v any) int {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		return len(b)
	}
	engineer := ""
	for _, e := range gamedata.AllEngineers() {
		if len(e.Name) > len(engineer) {
			engineer = e.Name
		}
	}
	// The notes on where an entry starts and on its effect, of which an entry
	// with a grade to do has one at most: the longest is counted.
	start := ""
	for _, change := range []func(*commander.FittedEngineering){
		func(e *commander.FittedEngineering) { e.Known = commander.NotKnownSinceAChange },
		func(e *commander.FittedEngineering) { e.EffectKnown = commander.NotKnownSinceAChange },
		func(e *commander.FittedEngineering) { *e = engineered("Made_Up_Blueprint", 3, 0.5) },
	} {
		v := planInputsView()
		change(&v.Loadout.Modules[1].Engineering)
		_, got := planAnswer(t, v, ep1Entry())
		notes := notesOf(rowsOf(t, got, "entries")[0])
		if len(notes) != 1 {
			t.Fatalf("notes = %q, want the one on the start or the effect", notes)
		}
		if len(notes[0]) > len(start) {
			start = notes[0]
		}
	}
	label := longText(40)
	var extra []any
	for grade := 1; grade < engineering.MaxGrade; grade++ {
		extra = append(extra, map[string]any{"grade": grade, "rolls": engineering.RankRiseRolls})
	}
	entry := size(map[string]any{
		"do_first": label, "extra_rolls": extra, "slot": longText(40),
		"notes": []string{start, noRankNote(engineer), doFirstNote(label, engineer), extraRollsNote(engineer)},
	})
	return engineering.MaxPlanEntries*entry + size(rankRiseNoteOf(1)) - size(rankRiseNoteOf(0))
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
	"entries[].rolls", "entries[].estimate", "entries[].do_first",
	"entries[].extra_rolls", "entries[].extra_rolls[]", "entries[].extra_rolls[].grade", "entries[].extra_rolls[].rolls",
	"entries[].notes", "entries[].notes[]",
	"materials", "materials[]", "materials[].name", "materials[].symbol", "materials[].category", "materials[].grade", "materials[].need",
	"materials[].held", "materials[].shortfall", "materials[].cap", "materials[].need_above_cap", "materials[].used_by", "materials[].used_by[]",
	"rolls_total", "estimate", "merc_coin_total", "kinds_short", "holdings_as_of", "changes_since_list", "early_move_note", "rank_rise_note",
	"ship", "ship.type", "ship.type_code", "ship.name", "ship.ident", "ship.id", "loadout_as_of", "ship_in_storage",
}, envelopeFields...)

// onlyListedEngineeringPlan fills the inputs with a marker in every text the
// tool could show, and checks that the answer holds only engineering_plan's
// fields, each marker only where its field goes, and nothing of the journal's
// names, the engineering in place or, without ship_id, the ship's code, name
// and ident that the answer does not show.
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
	// Felicity Farseer at rank 3, so the drive's count lets the rank rise and
	// the answer has its note.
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
		"M-slotname": "entries[].slot", "M-modname": "entries[].module", "M-shiptypename": "ship.type",
	})
	// The label is the entry's, and names it where a material is used.
	for path, value := range leaves(got, "") {
		if s, ok := value.(string); ok && strings.Contains(s, "M-entrylabel") && path != "entries[].label" && path != "materials[].used_by[]" {
			t.Errorf("%s holds the label", path)
		}
	}
	for _, hidden := range []string{"M-shiptypecode", "M-shipname", "M-shipident", "M-fittedcode", "M-blueprint",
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

	// With the drive at grade 3, full, a grade is marked: the extra rolls are
	// given, or the label of the entry to do first, which the label's own field
	// and the entry's note alone hold besides.
	marked := v
	marked.Loadout.Modules = slices.Clone(v.Loadout.Modules)
	marked.Loadout.Modules[1].Engineering.Blueprint = commander.Some("FSD_LongRange")
	marked.Loadout.Modules[1].Engineering.Grade, marked.Loadout.Modules[1].Engineering.Progress = commander.Some(3), commander.Some(1.0)
	first := kindTo(3)
	first["label"], first["engineer"] = "M-firstlabel", "Felicity Farseer"
	for field, entries := range map[string][]any{"extra_rolls": {entry}, "do_first": {entry, first}} {
		text, got := planAnswer(t, marked, entries...)
		onlyListed(t, text, got, engineeringPlanFields, map[string]string{
			"M-slotname": "entries[].slot", "M-modname": "entries[].module", "M-shiptypename": "ship.type",
		})
		row := rowsOf(t, got, "entries")[0]
		if row[field] == nil {
			t.Errorf("the entry has no %s: the test no longer reaches it", field)
		}
		if field == "do_first" && row[field] != "M-firstlabel" {
			t.Errorf("do_first = %v, want the label of the entry", row[field])
		}
		for _, hidden := range []string{"M-label", "M-valuetext", "M-engineer", "M-effectcode", "M-journalname", "M-fittedcode"} {
			if strings.Contains(text, hidden) {
				t.Errorf("the answer holds %s, which no field shows", hidden)
			}
		}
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
