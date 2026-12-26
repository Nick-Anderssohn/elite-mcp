package engineering

import (
	"encoding/json"
	"errors"
	"fmt"
	"math/rand"
	"reflect"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The engineers the tests name, by the id the journal gives.
const (
	billTurner      gamedata.EngineerID = 300010
	heraTani        gamedata.EngineerID = 300090
	felicityFarseer gamedata.EngineerID = 300100
	marshaHicks     gamedata.EngineerID = 300150
	elviraMartuuk   gamedata.EngineerID = 300160
	professorPalin  gamedata.EngineerID = 300220
	loriJameson     gamedata.EngineerID = 300230
	melBrandon      gamedata.EngineerID = 300280
	chloeSedesi     gamedata.EngineerID = 300300
)

// The module groups the tests use.
const (
	fsd        gamedata.ModuleGroup = "frame_shift_drive"
	thrusters  gamedata.ModuleGroup = "thrusters"
	powerPlant gamedata.ModuleGroup = "power_plant"
	fuelScoop  gamedata.ModuleGroup = "fuel_scoop"
	cellBank   gamedata.ModuleGroup = "shield_cell_bank"
)

// blueprint returns the table's blueprint of a family, as looked up for a
// module group.
func blueprint(t *testing.T, group gamedata.ModuleGroup, key string) gamedata.Blueprint {
	t.Helper()
	for _, b := range gamedata.BlueprintsFor(group) {
		if b.Key == key {
			return b
		}
	}
	t.Fatalf("no blueprint %q on %s", key, group)
	return gamedata.Blueprint{}
}

// effect returns the table's experimental effect of a symbol.
func effect(t *testing.T, symbol string) *gamedata.Effect {
	t.Helper()
	e, ok := gamedata.EffectBySymbol(symbol)
	if !ok {
		t.Fatalf("no effect %q", symbol)
	}
	return &e
}

// engineer returns the table's engineer of an id.
func engineer(t *testing.T, id gamedata.EngineerID) *gamedata.Engineer {
	t.Helper()
	e, ok := gamedata.EngineerByID(id)
	if !ok {
		t.Fatalf("no engineer %d", id)
	}
	return &e
}

// at gives each engineer named the standing of unlocked at a rank.
func at(ranks map[gamedata.EngineerID]int) map[gamedata.EngineerID]Standing {
	out := map[gamedata.EngineerID]Standing{}
	for id, r := range ranks {
		out[id] = Standing{Unlocked: true, Rank: r}
	}
	return out
}

// everyoneAt5 is every engineer unlocked at rank 5.
func everyoneAt5() map[gamedata.EngineerID]Standing {
	out := map[gamedata.EngineerID]Standing{}
	for _, e := range gamedata.AllEngineers() {
		out[e.ID] = Standing{Unlocked: true, Rank: 5}
	}
	return out
}

// madeUp is a made-up blueprint on some module groups, with a recipe for each
// grade given and a top grade of 5. Its materials are real symbols, so caps
// apply; every count is made up.
func madeUp(key string, groups []gamedata.ModuleGroup, recipes map[int][]gamedata.Ingredient) gamedata.Blueprint {
	b := gamedata.Blueprint{Key: key, Name: "Made Up " + key, Groups: groups, TopGrade: 5}
	for g := 1; g <= 5; g++ {
		if in, ok := recipes[g]; ok {
			b.Grades = append(b.Grades, gamedata.BlueprintGrade{Grade: g, Ingredients: in})
		}
	}
	return b
}

func ing(material string, count int) gamedata.Ingredient {
	return gamedata.Ingredient{Material: material, Count: count}
}

func mustPlan(t *testing.T, entries []Entry, standings map[gamedata.EngineerID]Standing, holdings map[string]int) Result {
	t.Helper()
	r, err := Plan(entries, standings, holdings)
	if err != nil {
		t.Fatalf("Plan: %v", err)
	}
	if len(r.Entries) != len(entries) {
		t.Fatalf("Plan gave %d entries for %d", len(r.Entries), len(entries))
	}
	return r
}

func rollsOf(steps []GradeStep) []int {
	var out []int
	for _, s := range steps {
		out = append(out, s.Rolls)
	}
	return out
}

func gradesOf(steps []GradeStep) []int {
	var out []int
	for _, s := range steps {
		out = append(out, s.Grade)
	}
	return out
}

// markedOf returns the grades marked RankMustRiseFirst.
func markedOf(steps []GradeStep) []int {
	var out []int
	for _, s := range steps {
		if s.RankMustRiseFirst {
			out = append(out, s.Grade)
		}
	}
	return out
}

// rangeTo is an entry of a frame shift drive to a grade of Increased FSD
// Range, from nothing or from a fitted drive.
func rangeTo(t *testing.T, target int, f *Fitted) Entry {
	t.Helper()
	return Entry{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: target, Fitted: f}
}

// fittedAt is a fitted drive with Increased FSD Range at a grade and progress.
func fittedAt(slot string, grade int, progress float64) *Fitted {
	return &Fitted{Slot: slot, BlueprintKey: "fsdlongrange", Grade: grade, Progress: progress, EffectKnown: true, Known: true}
}

func material(t *testing.T, r Result, symbol string) MaterialNeed {
	t.Helper()
	for _, m := range r.Materials {
		if m.Material.Symbol == symbol {
			return m
		}
	}
	t.Fatalf("no material %q in the result", symbol)
	return MaterialNeed{}
}

func names(es []gamedata.Engineer) []string {
	var out []string
	for _, e := range es {
		out = append(out, e.Name)
	}
	return out
}

// ep1 is the plan of scenario EP1: a frame shift drive with Increased FSD
// Range at grade 3, one of its three rolls done, taken to grade 5 with Mass
// Manager.
func ep1(t *testing.T) []Entry {
	return []Entry{{
		Group:       fsd,
		Blueprint:   blueprint(t, fsd, "fsdlongrange"),
		TargetGrade: 5,
		Effect:      effect(t, "special_fsd_heavy"),
		Fitted: &Fitted{
			Slot: "FrameShiftDrive", BlueprintKey: "fsdlongrange", Grade: 3, Progress: 0.333333,
			EffectKnown: true, Known: true,
		},
	}}
}

// ep2 is the plan of scenario EP2: Dirty Drive Tuning with Drag Drives on
// the thrusters and Overcharged on the power plant, both to grade 5.
func ep2(t *testing.T) []Entry {
	return []Entry{
		{
			Group: thrusters, Blueprint: blueprint(t, thrusters, "enginedirty"), TargetGrade: 5,
			Effect: effect(t, "special_engine_overloaded"),
			Fitted: &Fitted{Slot: "MainEngines", EffectKnown: true, Known: true},
		},
		{
			Group: powerPlant, Blueprint: blueprint(t, powerPlant, "powerplantboosted"), TargetGrade: 5,
			Fitted: &Fitted{Slot: "PowerPlant", EffectKnown: true, Known: true},
		},
	}
}

// scenarioStandings are the engineers of the scenarios' folder: Felicity
// Farseer, Professor Palin and Hera Tani, each unlocked at rank 5.
func scenarioStandings() map[gamedata.EngineerID]Standing {
	return at(map[gamedata.EngineerID]int{felicityFarseer: 5, professorPalin: 5, heraTani: 5})
}

func TestWhereAnEntryStarts(t *testing.T) {
	fsdEntry := func(f *Fitted) []Entry {
		return []Entry{{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 5, Fitted: f}}
	}
	standings := at(map[gamedata.EngineerID]int{felicityFarseer: 5})
	nothing := Start{Grade: 1, Progress: 0, From: FromNothing}

	t.Run("same_blueprint", func(t *testing.T) {
		r := mustPlan(t, ep1(t), scenarioStandings(), map[string]int{})
		e := r.Entries[0]
		if want := (Start{Grade: 3, Progress: 0.333333, From: FromLoadout}); e.Start != want {
			t.Errorf("Start = %+v; want %+v", e.Start, want)
		}
		if got := gradesOf(e.Grades); !slices.Equal(got, []int{3, 4, 5}) {
			t.Errorf("grades = %v; want [3 4 5]", got)
		}
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{2, 4, 5}) {
			t.Errorf("rolls = %v; want [2 4 5]", got)
		}
		if e.Effect == nil || e.Effect.Rolls != 1 {
			t.Errorf("effect = %+v; want one roll", e.Effect)
		}
		if e.Rolls != 12 || r.RollsTotal != 12 {
			t.Errorf("rolls = %d, total %d; want 12", e.Rolls, r.RollsTotal)
		}
		if e.Replaces != "" || e.EngineeringNotKnown || e.AlreadyDone {
			t.Errorf("entry = %+v; want no replacement, known engineering, not done", e)
		}
		// Each of grade 3's two rolls left spends the recipe once.
		want := []gamedata.Ingredient{ing("phosphorus", 2), ing("chemicalprocessors", 2), ing("wakesolutions", 2)}
		if got := e.Grades[0].Materials; !slices.Equal(got, want) {
			t.Errorf("grade 3 materials = %v; want %v", got, want)
		}
	})

	t.Run("another_blueprint_is_replaced", func(t *testing.T) {
		r := mustPlan(t, fsdEntry(&Fitted{BlueprintKey: "fsdfastboot", Grade: 5, Progress: 1, EffectKnown: true, Known: true}), standings, nil)
		e := r.Entries[0]
		if e.Start != nothing {
			t.Errorf("Start = %+v; want %+v", e.Start, nothing)
		}
		if e.Replaces != "fsdfastboot" {
			t.Errorf("Replaces = %q; want fsdfastboot", e.Replaces)
		}
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
			t.Errorf("rolls = %v; want [1 2 3 4 5]", got)
		}
	})

	t.Run("not_engineered", func(t *testing.T) {
		r := mustPlan(t, fsdEntry(&Fitted{EffectKnown: true, Known: true}), standings, nil)
		e := r.Entries[0]
		if e.Start != nothing || e.Replaces != "" || e.EngineeringNotKnown {
			t.Errorf("entry = %+v; want a start from nothing, replacing nothing", e)
		}
		if e.Rolls != 15 {
			t.Errorf("rolls = %d; want 15", e.Rolls)
		}
	})

	t.Run("engineering_not_known", func(t *testing.T) {
		// What the slot held before is not read when it is not known.
		r := mustPlan(t, fsdEntry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 4, Progress: 0.5, Known: false}), standings, nil)
		e := r.Entries[0]
		if e.Start != nothing || !e.EngineeringNotKnown || e.Replaces != "" {
			t.Errorf("entry = %+v; want a start from nothing, engineering not known", e)
		}
		if e.Rolls != 15 {
			t.Errorf("rolls = %d; want 15", e.Rolls)
		}
	})

	t.Run("a_kind_of_module", func(t *testing.T) {
		r := mustPlan(t, fsdEntry(nil), standings, nil)
		e := r.Entries[0]
		if e.Start != nothing || e.EngineeringNotKnown || e.Replaces != "" {
			t.Errorf("entry = %+v; want a start from nothing", e)
		}
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
			t.Errorf("rolls = %v; want [1 2 3 4 5]", got)
		}
	})

	t.Run("already_at_the_target", func(t *testing.T) {
		for _, progress := range []float64{1, 0.9975} {
			r := mustPlan(t, fsdEntry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 5, Progress: progress, EffectKnown: true, Known: true}), standings, nil)
			e := r.Entries[0]
			if !e.AlreadyDone || len(e.Grades) != 0 || e.Rolls != 0 || r.RollsTotal != 0 || len(r.Materials) != 0 {
				t.Errorf("progress %v: entry = %+v, materials %v; want done, no rolls, no needs", progress, e, r.Materials)
			}
		}
		// At the target grade with progress still to make, only that grade
		// is left.
		r := mustPlan(t, fsdEntry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 5, Progress: 0.4, EffectKnown: true, Known: true}), standings, nil)
		e := r.Entries[0]
		if e.AlreadyDone || !slices.Equal(gradesOf(e.Grades), []int{5}) || !slices.Equal(rollsOf(e.Grades), []int{3}) {
			t.Errorf("part done: entry = %+v; want grade 5 with 3 rolls", e)
		}
	})

	t.Run("above_the_target", func(t *testing.T) {
		entries := fsdEntry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 5, Progress: 0.2, EffectKnown: true, Known: true})
		entries[0].TargetGrade = 3
		r := mustPlan(t, entries, standings, nil)
		e := r.Entries[0]
		if !e.AlreadyDone || len(e.Grades) != 0 || e.Rolls != 0 {
			t.Errorf("entry = %+v; want done with no rolls", e)
		}
		if e.Start.Grade != 5 || e.Start.From != FromLoadout {
			t.Errorf("Start = %+v; want grade 5 from the loadout", e.Start)
		}
	})

	t.Run("finished_grade_below_the_target", func(t *testing.T) {
		// A grade finished in full starts the plan at the next one.
		r := mustPlan(t, fsdEntry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 3, Progress: 1, EffectKnown: true, Known: true}), standings, nil)
		if got := gradesOf(r.Entries[0].Grades); !slices.Equal(got, []int{4, 5}) {
			t.Errorf("grades = %v; want [4 5]", got)
		}
	})
}

func TestGradeAboveTheRank(t *testing.T) {
	entries := []Entry{{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 5}}

	t.Run("counted_as_the_rank_rises", func(t *testing.T) {
		r := mustPlan(t, entries, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), nil)
		e := r.Entries[0]
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{3, 4, 5, 5, 5}) {
			t.Errorf("rolls = %v; want [3 4 5 5 5]", got)
		}
		// Grade 3 starts at rank 3 and raises it to 4, grade 4 to 5.
		var ranks []int
		for _, g := range e.Grades {
			ranks = append(ranks, g.Rank)
		}
		if !slices.Equal(ranks, []int{3, 3, 3, 4, 5}) {
			t.Errorf("ranks counted = %v; want [3 3 3 4 5]", ranks)
		}
		if e.EngineerRank != 3 {
			t.Errorf("EngineerRank = %d; want 3, the rank now", e.EngineerRank)
		}
		if got := markedOf(e.Grades); len(got) != 0 {
			t.Errorf("marked = %v; want none: the plan's own rolls raise the rank", got)
		}
	})

	t.Run("marked_when_the_rolls_before_do_not_raise_the_rank", func(t *testing.T) {
		part := slices.Clone(entries)
		part[0].Fitted = fittedAt("FrameShiftDrive", 3, 1)
		r := mustPlan(t, part, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), nil)
		e := r.Entries[0]
		if got := markedOf(e.Grades); !slices.Equal(got, []int{4}) {
			t.Errorf("marked = %v; want grade 4 alone", got)
		}
		if g := e.Grades[0]; g.Grade != 4 || g.Rank != 4 || g.Rolls != 5 || g.GradeRolls != 5 {
			t.Errorf("grade %+v; want grade 4 counted from rank 4, five rolls", g)
		}
	})
}

func TestGradesMarkedAreCounted(t *testing.T) {
	fsdTo5 := func(f *Fitted, named *gamedata.Engineer) Entry {
		return Entry{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 5, Fitted: f, Engineer: named}
	}
	cases := []struct {
		name      string
		entries   []Entry
		standings map[gamedata.EngineerID]Standing
		want      int
	}{
		{"none", []Entry{fsdTo5(nil, nil)}, at(map[gamedata.EngineerID]int{felicityFarseer: 5}), 0},
		// Grades 4 and 5 are above the rank now, and the plan raises it to
		// them.
		{"none_from_nothing", []Entry{fsdTo5(nil, nil)}, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), 0},
		{"none_from_nothing_with_an_engineer_not_unlocked", []Entry{fsdTo5(nil, engineer(t, elviraMartuuk))},
			map[gamedata.EngineerID]Standing{elviraMartuuk: {Unlocked: false, Rank: 4}}, 0},
		// The count is over every entry: grades 3 and 4 of the drive at rank
		// 1, and grade 5 of the thrusters at rank 4.
		{"two_entries", []Entry{
			fsdTo5(fittedAt("FrameShiftDrive", 3, 0.8), engineer(t, felicityFarseer)),
			{Group: thrusters, Blueprint: blueprint(t, thrusters, "enginedirty"), TargetGrade: 5, Engineer: engineer(t, professorPalin),
				Fitted: &Fitted{Slot: "MainEngines", BlueprintKey: "enginedirty", Grade: 4, Progress: 1, EffectKnown: true, Known: true}},
		}, at(map[gamedata.EngineerID]int{felicityFarseer: 1, professorPalin: 4}), 3},
		// Grade 4 is finished, so it takes no roll and is no grade step:
		// only grade 5 is counted.
		{"a_grade_with_no_roll_left_is_not_counted", []Entry{fsdTo5(fittedAt("FrameShiftDrive", 4, 1), nil)},
			at(map[gamedata.EngineerID]int{felicityFarseer: 3}), 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := mustPlan(t, c.entries, c.standings, nil)
			if r.GradesMarked != c.want {
				t.Errorf("GradesMarked = %d; want %d", r.GradesMarked, c.want)
			}
			marked := 0
			for _, e := range r.Entries {
				marked += len(markedOf(e.Grades))
			}
			if marked != r.GradesMarked {
				t.Errorf("GradesMarked = %d; the grades marked are %d", r.GradesMarked, marked)
			}
		})
	}
}

func TestTargetAboveTheTopGrade(t *testing.T) {
	entries := []Entry{
		{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 5},
		{Group: cellBank, Blueprint: blueprint(t, cellBank, "shieldcellbankrapid"), TargetGrade: 5},
	}
	_, err := Plan(entries, everyoneAt5(), nil)
	var top *TargetAboveTopGradeError
	if !errors.As(err, &top) {
		t.Fatalf("err = %v; want a TargetAboveTopGradeError", err)
	}
	if top.Entry != 1 || top.TopGrade != 4 || top.TargetGrade != 5 || top.Blueprint == "" {
		t.Errorf("err = %+v; want entry 1, top grade 4, target 5, the blueprint's name", top)
	}
	if top.EntryIndex() != 1 || top.EntryField() != FieldTargetGrade || top.Error() == "" {
		t.Errorf("err names entry %d, field %s", top.EntryIndex(), top.EntryField())
	}
	// At the top grade it is planned.
	entries[1].TargetGrade = 4
	mustPlan(t, entries, everyoneAt5(), nil)
}

func TestExperimentalEffectIsOneRoll(t *testing.T) {
	massManager := effect(t, "special_fsd_heavy")
	entry := func(f *Fitted, target int) []Entry {
		return []Entry{{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: target, Effect: massManager, Fitted: f}}
	}
	standings := at(map[gamedata.EngineerID]int{felicityFarseer: 5})

	t.Run("added", func(t *testing.T) {
		r := mustPlan(t, entry(nil, 1), standings, map[string]int{})
		e := r.Entries[0]
		if e.Effect == nil || e.Effect.Rolls != 1 || e.Effect.AlreadyApplied || e.Effect.NotKnown || e.Effect.RecipeNotKnown {
			t.Fatalf("effect = %+v; want one roll with its recipe", e.Effect)
		}
		if !slices.Equal(e.Effect.Materials, massManager.Ingredients) {
			t.Errorf("effect materials = %v; want the effect's recipe %v", e.Effect.Materials, massManager.Ingredients)
		}
		if e.Rolls != 2 || r.RollsTotal != 2 {
			t.Errorf("rolls = %d, total %d; want 1 for grade 1 and 1 for the effect", e.Rolls, r.RollsTotal)
		}
		for _, in := range massManager.Ingredients {
			if m := material(t, r, in.Material); m.Need < in.Count {
				t.Errorf("need of %s = %d; want at least %d", in.Material, m.Need, in.Count)
			}
		}
	})

	t.Run("already_applied", func(t *testing.T) {
		r := mustPlan(t, entry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 5, Progress: 1, EffectSymbol: "Special_FSD_Heavy", EffectKnown: true, Known: true}, 5), standings, nil)
		e := r.Entries[0]
		if e.Effect == nil || e.Effect.Rolls != 0 || !e.Effect.AlreadyApplied || len(e.Effect.Materials) != 0 {
			t.Fatalf("effect = %+v; want already applied, no roll", e.Effect)
		}
		if e.Rolls != 0 || len(r.Materials) != 0 {
			t.Errorf("rolls = %d, materials %v; want none", e.Rolls, r.Materials)
		}
	})

	t.Run("counted_again_after_a_new_blueprint", func(t *testing.T) {
		r := mustPlan(t, entry(&Fitted{BlueprintKey: "fsdfastboot", Grade: 5, Progress: 1, EffectSymbol: "special_fsd_heavy", EffectKnown: true, Known: true}, 5), standings, nil)
		e := r.Entries[0]
		if e.Effect == nil || e.Effect.Rolls != 1 || e.Effect.AlreadyApplied {
			t.Fatalf("effect = %+v; want one roll: a new blueprint clears the effect", e.Effect)
		}
		if e.Rolls != 16 {
			t.Errorf("rolls = %d; want 15 and 1", e.Rolls)
		}
	})

	t.Run("no_agreed_recipe", func(t *testing.T) {
		const group gamedata.ModuleGroup = "mine_launcher"
		ion := effect(t, "special_choke_canister")
		if len(ion.Ingredients) != 0 {
			t.Fatalf("the table now gives %s a recipe; pick another effect with none", ion.Symbol)
		}
		sturdy := blueprint(t, group, "weaponsturdy")
		entries := []Entry{{Group: group, Blueprint: sturdy, TargetGrade: 1, Effect: ion}}
		r := mustPlan(t, entries, everyoneAt5(), nil)
		e := r.Entries[0]
		if e.Effect == nil || e.Effect.Rolls != 1 || !e.Effect.RecipeNotKnown || len(e.Effect.Materials) != 0 {
			t.Fatalf("effect = %+v; want one roll whose materials are not known", e.Effect)
		}
		want := []MissingRecipe{{Entry: 0, EffectSymbol: ion.Symbol}}
		if !reflect.DeepEqual(r.NoRecipe, want) {
			t.Errorf("NoRecipe = %+v; want %+v", r.NoRecipe, want)
		}
		needs, _, _, err := Needs(entries, everyoneAt5())
		if err != nil {
			t.Fatal(err)
		}
		recipe, _ := sturdy.Recipe(1)
		if len(needs) != len(recipe.Ingredients) {
			t.Errorf("needs = %v; want only grade 1's recipe %v", needs, recipe.Ingredients)
		}
	})

	t.Run("effect_not_known", func(t *testing.T) {
		r := mustPlan(t, entry(&Fitted{BlueprintKey: "fsdlongrange", Grade: 5, Progress: 1, EffectSymbol: "", EffectKnown: false, Known: true}, 5), standings, nil)
		e := r.Entries[0]
		if e.Effect == nil || e.Effect.Rolls != 1 || !e.Effect.NotKnown || e.Effect.AlreadyApplied {
			t.Fatalf("effect = %+v; want one roll, not known whether applied", e.Effect)
		}
		if !slices.Equal(e.Effect.Materials, massManager.Ingredients) {
			t.Errorf("effect materials = %v; want %v", e.Effect.Materials, massManager.Ingredients)
		}
	})
}

func TestWhichEngineer(t *testing.T) {
	dirty := func(t *testing.T, target int, named *gamedata.Engineer) []Entry {
		return []Entry{{Group: thrusters, Blueprint: blueprint(t, thrusters, "enginedirty"), TargetGrade: target, Engineer: named}}
	}

	t.Run("named", func(t *testing.T) {
		entries := []Entry{{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 2, Engineer: engineer(t, elviraMartuuk)}}
		r := mustPlan(t, entries, at(map[gamedata.EngineerID]int{elviraMartuuk: 2, felicityFarseer: 5}), nil)
		e := r.Entries[0]
		if e.Engineer == nil || e.Engineer.ID != elviraMartuuk || e.EngineerAssumed || !e.EngineerUnlocked || e.EngineerRank != 2 {
			t.Errorf("engineer %+v assumed %t unlocked %t rank %d; want Elvira Martuuk, named, unlocked at 2", e.Engineer, e.EngineerAssumed, e.EngineerUnlocked, e.EngineerRank)
		}
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{4, 5}) {
			t.Errorf("rolls = %v; want [4 5] at rank 2", got)
		}
	})

	t.Run("highest_ranked_unlocked", func(t *testing.T) {
		// Felicity Farseer is at rank 5 too, but offers thrusters to grade 3
		// only.
		standings := at(map[gamedata.EngineerID]int{professorPalin: 4, melBrandon: 5, chloeSedesi: 3, felicityFarseer: 5})
		r := mustPlan(t, dirty(t, 5, nil), standings, nil)
		e := r.Entries[0]
		if e.Engineer == nil || e.Engineer.ID != melBrandon || !e.EngineerAssumed || e.EngineerRank != 5 {
			t.Errorf("engineer %+v assumed %t rank %d; want Mel Brandon, assumed, rank 5", e.Engineer, e.EngineerAssumed, e.EngineerRank)
		}
		if len(e.ToUnlock) != 0 {
			t.Errorf("ToUnlock = %v; want none", names(e.ToUnlock))
		}
		// To grade 3, Felicity Farseer offers it and is the first by name of
		// those at rank 5.
		r = mustPlan(t, dirty(t, 3, nil), standings, nil)
		if got := r.Entries[0].Engineer; got == nil || got.ID != felicityFarseer {
			t.Errorf("to grade 3: engineer %+v; want Felicity Farseer", got)
		}
	})

	t.Run("tie_goes_by_name", func(t *testing.T) {
		standings := at(map[gamedata.EngineerID]int{professorPalin: 5, melBrandon: 5, chloeSedesi: 5})
		r := mustPlan(t, dirty(t, 5, nil), standings, nil)
		if got := r.Entries[0].Engineer; got == nil || got.ID != chloeSedesi {
			t.Errorf("engineer %+v; want Chloe Sedesi, the first by name", got)
		}
	})

	t.Run("none_unlocked", func(t *testing.T) {
		standings := map[gamedata.EngineerID]Standing{felicityFarseer: {Unlocked: false}, melBrandon: {Unlocked: false, Rank: 0}}
		r := mustPlan(t, dirty(t, 5, nil), standings, nil)
		e := r.Entries[0]
		if e.Engineer != nil || e.EngineerAssumed || e.EngineerUnlocked || e.EngineerRank != 0 {
			t.Errorf("engineer %+v assumed %t unlocked %t; want none", e.Engineer, e.EngineerAssumed, e.EngineerUnlocked)
		}
		if got, want := names(e.ToUnlock), []string{"Chloe Sedesi", "Mel Brandon", "Professor Palin"}; !slices.Equal(got, want) {
			t.Errorf("ToUnlock = %v; want %v", got, want)
		}
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{5, 5, 5, 5, 5}) {
			t.Errorf("rolls = %v; want five of each grade, counted from rank 1", got)
		}
		if got := markedOf(e.Grades); len(got) != 0 {
			t.Errorf("marked = %v; want none: the entry's own rolls raise the rank", got)
		}
	})

	t.Run("named_engineer_does_not_offer_the_grade", func(t *testing.T) {
		_, err := Plan(dirty(t, 5, engineer(t, felicityFarseer)), everyoneAt5(), nil)
		var not *EngineerDoesNotOfferError
		if !errors.As(err, &not) {
			t.Fatalf("err = %v; want an EngineerDoesNotOfferError", err)
		}
		if not.Engineer.ID != felicityFarseer || not.OffersUpTo != 3 || not.TargetGrade != 5 || not.Group != thrusters {
			t.Errorf("err = %+v; want Felicity Farseer offering up to 3, not 5", not)
		}
		if got, want := names(not.OfferedBy), []string{"Chloe Sedesi", "Mel Brandon", "Professor Palin"}; !slices.Equal(got, want) {
			t.Errorf("OfferedBy = %v; want %v", got, want)
		}
		if not.EntryIndex() != 0 || not.EntryField() != FieldEngineer || not.Error() == "" {
			t.Errorf("err names entry %d, field %s", not.EntryIndex(), not.EntryField())
		}
	})

	t.Run("named_engineer_does_not_work_on_the_module", func(t *testing.T) {
		_, err := Plan(dirty(t, 2, engineer(t, heraTani)), everyoneAt5(), nil)
		var not *EngineerDoesNotOfferError
		if !errors.As(err, &not) {
			t.Fatalf("err = %v; want an EngineerDoesNotOfferError", err)
		}
		if not.Engineer.ID != heraTani || not.OffersUpTo != 0 {
			t.Errorf("err = %+v; want Hera Tani offering nothing on thrusters", not)
		}
		if len(not.OfferedBy) == 0 || !slices.Contains(names(not.OfferedBy), "Felicity Farseer") {
			t.Errorf("OfferedBy = %v; want those who offer grade 2, Felicity Farseer among them", names(not.OfferedBy))
		}
	})
}

func TestScenarioPlans(t *testing.T) {
	t.Run("EP1", func(t *testing.T) {
		r := mustPlan(t, ep1(t), scenarioStandings(), map[string]int{"phosphorus": 1})
		e := r.Entries[0]
		if e.Engineer == nil || e.Engineer.ID != felicityFarseer || !e.EngineerAssumed {
			t.Errorf("engineer %+v assumed %t; want Felicity Farseer, assumed", e.Engineer, e.EngineerAssumed)
		}
		if r.RollsTotal != 12 || r.KindsShort == 0 || !r.EarlyMoveNote {
			t.Errorf("total %d, kinds short %d, note %t; want 12, some, the note", r.RollsTotal, r.KindsShort, r.EarlyMoveNote)
		}
		if m := material(t, r, "phosphorus"); m.Need != 2 || m.Held != 1 || m.Shortfall != 1 {
			t.Errorf("phosphorus = %+v; want need 2, held 1, short 1", m)
		}
	})

	t.Run("EP2", func(t *testing.T) {
		r := mustPlan(t, ep2(t), scenarioStandings(), map[string]int{})
		if got := r.Entries[0].Engineer; got == nil || got.ID != professorPalin {
			t.Errorf("thrusters engineer %+v; want Professor Palin", got)
		}
		if got := r.Entries[1].Engineer; got == nil || got.ID != heraTani {
			t.Errorf("power plant engineer %+v; want Hera Tani", got)
		}
		for i, e := range r.Entries {
			if got := rollsOf(e.Grades); !slices.Equal(got, []int{1, 2, 3, 4, 5}) {
				t.Errorf("entry %d rolls = %v; want [1 2 3 4 5]", i, got)
			}
		}
		if r.RollsTotal != 31 || r.KindsShort == 0 || !r.EarlyMoveNote {
			t.Errorf("total %d, kinds short %d, note %t; want 31, some, the note", r.RollsTotal, r.KindsShort, r.EarlyMoveNote)
		}
	})
}

func TestPlanTotals(t *testing.T) {
	standings := everyoneAt5()
	kind := func(group gamedata.ModuleGroup, b gamedata.Blueprint, target int) Entry {
		return Entry{Group: group, Blueprint: b, TargetGrade: target}
	}

	t.Run("need_held_shortfall", func(t *testing.T) {
		// At rank 5, grade 1 takes one roll and grade 2 two.
		b := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{
			1: {ing("iron", 2), ing("nickel", 1)},
			2: {ing("iron", 1), ing("arsenic", 3)},
		})
		r := mustPlan(t, []Entry{kind(fsd, b, 2)}, standings, map[string]int{"iron": 10, "Arsenic": 2})
		want := []struct {
			symbol                string
			need, held, shortfall int
		}{
			{"arsenic", 6, 2, 4},
			{"nickel", 1, 0, 1},
			{"iron", 4, 10, 0},
		}
		if len(r.Materials) != len(want) {
			t.Fatalf("materials = %+v; want %d rows", r.Materials, len(want))
		}
		for i, w := range want {
			m := r.Materials[i]
			if m.Material.Symbol != w.symbol || m.Need != w.need || m.Held != w.held || m.Shortfall != w.shortfall {
				t.Errorf("row %d = %s need %d held %d short %d; want %+v", i, m.Material.Symbol, m.Need, m.Held, m.Shortfall, w)
			}
			if !m.InTable || !slices.Equal(m.UsedBy, []int{0}) {
				t.Errorf("row %d: in table %t, used by %v; want in the table, used by entry 0", i, m.InTable, m.UsedBy)
			}
		}
		if !r.HoldingsKnown || r.KindsShort != 2 || r.RollsTotal != 3 {
			t.Errorf("holdings known %t, kinds short %d, rolls %d; want true, 2, 3", r.HoldingsKnown, r.KindsShort, r.RollsTotal)
		}
	})

	t.Run("shared_by_two_entries", func(t *testing.T) {
		a := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{1: {ing("iron", 2)}})
		b := madeUp("b", []gamedata.ModuleGroup{thrusters}, map[int][]gamedata.Ingredient{1: {ing("iron", 3), ing("carbon", 1)}})
		r := mustPlan(t, []Entry{kind(fsd, a, 1), kind(thrusters, b, 1)}, standings, map[string]int{"iron": 1})
		iron := material(t, r, "iron")
		if iron.Need != 5 || iron.Shortfall != 4 || !slices.Equal(iron.UsedBy, []int{0, 1}) {
			t.Errorf("iron = %+v; want need 5, short 4, used by both", iron)
		}
		if carbon := material(t, r, "carbon"); !slices.Equal(carbon.UsedBy, []int{1}) {
			t.Errorf("carbon used by %v; want [1]", carbon.UsedBy)
		}
	})

	t.Run("need_above_the_cap", func(t *testing.T) {
		// Arsenic is grade 2: a cap of 250. Iron is grade 1: 300.
		b := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{1: {ing("arsenic", 260), ing("iron", 300)}})
		r := mustPlan(t, []Entry{kind(fsd, b, 1)}, standings, map[string]int{"arsenic": 250})
		arsenic := material(t, r, "arsenic")
		if !arsenic.HasCap || arsenic.Cap != 250 || !arsenic.NeedAboveCap || arsenic.Shortfall != 10 {
			t.Errorf("arsenic = %+v; want cap 250, need above it, said not refused", arsenic)
		}
		iron := material(t, r, "iron")
		if !iron.HasCap || iron.Cap != 300 || iron.NeedAboveCap {
			t.Errorf("iron = %+v; want cap 300, need at it, not above", iron)
		}
	})

	t.Run("material_with_no_cap", func(t *testing.T) {
		// tg_abrasion03 is a row whose grade is in doubt; the other symbol is
		// in no table.
		b := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{1: {ing("tg_abrasion03", 500), ing("notamaterial", 1)}})
		r := mustPlan(t, []Entry{kind(fsd, b, 1)}, standings, map[string]int{})
		doubt := material(t, r, "tg_abrasion03")
		if doubt.HasCap || doubt.Cap != 0 || doubt.NeedAboveCap || !doubt.InTable {
			t.Errorf("tg_abrasion03 = %+v; want in the table with no cap", doubt)
		}
		unknown := material(t, r, "notamaterial")
		if unknown.HasCap || unknown.InTable || unknown.Need != 1 || unknown.Shortfall != 1 {
			t.Errorf("notamaterial = %+v; want in no table, no cap, still needed", unknown)
		}
	})

	t.Run("held_at_zero", func(t *testing.T) {
		b := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{1: {ing("iron", 2)}})
		r := mustPlan(t, []Entry{kind(fsd, b, 1)}, standings, map[string]int{"iron": 0})
		if iron := material(t, r, "iron"); iron.Held != 0 || iron.Shortfall != 2 || r.KindsShort != 1 {
			t.Errorf("iron = %+v, kinds short %d; want held 0, short 2", iron, r.KindsShort)
		}
		// A count below zero is held as zero.
		r = mustPlan(t, []Entry{kind(fsd, b, 1)}, standings, map[string]int{"iron": -3})
		if iron := material(t, r, "iron"); iron.Held != 0 || iron.Shortfall != 2 {
			t.Errorf("held below zero: iron = %+v; want held 0, short 2", iron)
		}
		// Holdings not known: the needs only.
		r = mustPlan(t, []Entry{kind(fsd, b, 1)}, standings, nil)
		if iron := material(t, r, "iron"); r.HoldingsKnown || iron.Need != 2 || iron.Held != 0 || iron.Shortfall != 0 || r.KindsShort != 0 {
			t.Errorf("holdings not known: iron = %+v, known %t, kinds short %d; want need 2 and nothing else", iron, r.HoldingsKnown, r.KindsShort)
		}
	})

	t.Run("merc_coin_is_summed_apart", func(t *testing.T) {
		scoop := blueprint(t, fuelScoop, "fuelscoopefficiency")
		entries := []Entry{
			kind(fuelScoop, scoop, 4),
			kind(fsd, blueprint(t, fsd, "fsdlongrange"), 1),
		}
		r := mustPlan(t, entries, standings, map[string]int{})
		var merc []int
		for _, g := range r.Entries[0].Grades {
			merc = append(merc, g.MercCoin)
		}
		// One roll of grade 1 at 10, two of grade 2 at 15, three of grade 3
		// at 20, four of grade 4 at 25, as the table gives each roll.
		if !slices.Equal(merc, []int{10, 30, 60, 100}) {
			t.Errorf("Merc Coin by grade = %v; want [10 30 60 100]", merc)
		}
		if r.MercCoinTotal != 200 {
			t.Errorf("MercCoinTotal = %d; want 200", r.MercCoinTotal)
		}
		for _, m := range r.Materials {
			if !m.InTable {
				t.Errorf("material %q is in no table: Merc Coin must never be a material", m.Material.Symbol)
			}
		}
	})

	t.Run("grade_with_no_recipe_is_listed", func(t *testing.T) {
		scoop := blueprint(t, fuelScoop, "fuelscoopefficiency")
		if _, ok := scoop.Recipe(5); ok {
			t.Fatal("the table now gives grade 5 of Scoop Rate Enhanced a recipe; pick another grade with none")
		}
		entries := []Entry{kind(fsd, blueprint(t, fsd, "fsdlongrange"), 1), kind(fuelScoop, scoop, 5)}
		r := mustPlan(t, entries, standings, nil)
		last := r.Entries[1].Grades[len(r.Entries[1].Grades)-1]
		if last.Grade != 5 || !last.RecipeNotKnown || last.Rolls != 5 || len(last.Materials) != 0 || last.MercCoin != 0 {
			t.Errorf("grade 5 = %+v; want five rolls with no recipe and no materials", last)
		}
		if want := []MissingRecipe{{Entry: 1, Grade: 5}}; !reflect.DeepEqual(r.NoRecipe, want) {
			t.Errorf("NoRecipe = %+v; want %+v", r.NoRecipe, want)
		}
		if r.RollsTotal != 1+15 {
			t.Errorf("RollsTotal = %d; want 16: a grade with no recipe still takes its rolls", r.RollsTotal)
		}
	})
}

func TestEarlyMoveNote(t *testing.T) {
	standings := at(map[gamedata.EngineerID]int{felicityFarseer: 5})
	plan := func(target int) Result {
		return mustPlan(t, []Entry{{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: target}}, standings, nil)
	}
	t.Run("applies", func(t *testing.T) {
		// Grade 4 takes four rolls at rank 5.
		if r := plan(4); !r.EarlyMoveNote {
			t.Error("to grade 4 at rank 5: no note; want it")
		}
		// At rank 3, grade 2 takes four rolls.
		r := mustPlan(t, []Entry{{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 2}}, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), nil)
		if !r.EarlyMoveNote {
			t.Error("to grade 2 at rank 3: no note; want it")
		}
	})
	t.Run("does_not_apply", func(t *testing.T) {
		if r := plan(3); r.EarlyMoveNote {
			t.Error("to grade 3 at rank 5: the note; want none")
		}
	})
}

func TestRowsInDoubtAreReported(t *testing.T) {
	scoop := blueprint(t, fuelScoop, "fuelscoopefficiency")
	const lifeSupport gamedata.ModuleGroup = "life_support"
	const fragment gamedata.ModuleGroup = "fragment_cannon"
	dazzle := effect(t, "special_blinding_shell")
	lightWeight := blueprint(t, lifeSupport, "misclightweight")
	efficient := blueprint(t, fragment, "weaponefficient")
	turner, lori := engineer(t, billTurner), engineer(t, loriJameson)
	offer := func(id gamedata.EngineerID, g gamedata.ModuleGroup) gamedata.EngineerOffer {
		for _, o := range gamedata.OffersOf(id) {
			if o.Group == g {
				return o
			}
		}
		t.Fatalf("engineer %d offers nothing on %s", id, g)
		return gamedata.EngineerOffer{}
	}
	loriLife := offer(loriJameson, lifeSupport)
	for _, row := range []struct{ what, reason string }{
		{"Scoop Rate Enhanced", scoop.Unsure},
		{"Dazzle Shell", dazzle.Unsure},
		{"Bill Turner", turner.Unsure},
		{"Lori Jameson on life support", loriLife.Unsure},
	} {
		if row.reason == "" {
			t.Fatalf("%s is no longer in doubt in the table; pick another row in doubt", row.what)
		}
	}
	noCap := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{1: {ing("tg_abrasion03", 1)}})

	entries := []Entry{
		{Group: fuelScoop, Blueprint: scoop, TargetGrade: 3, Engineer: turner},
		{Group: fragment, Blueprint: efficient, TargetGrade: 1, Effect: dazzle},
		{Group: lifeSupport, Blueprint: lightWeight, TargetGrade: 4, Engineer: lori},
		{Group: fsd, Blueprint: noCap, TargetGrade: 1},
		// The same blueprint in doubt again is reported once.
		{Group: fuelScoop, Blueprint: scoop, TargetGrade: 1},
	}
	r := mustPlan(t, entries, everyoneAt5(), nil)
	type key struct {
		kind DoubtKind
		key  string
	}
	got := map[key]int{}
	for _, d := range r.Doubts {
		got[key{d.Kind, d.Key}]++
		if d.Reason == "" || d.Name == "" {
			t.Errorf("doubt %+v has no reason or no name", d)
		}
	}
	want := []key{
		{DoubtBlueprint, scoop.Key},
		{DoubtEngineer, "300010"},
		{DoubtEffect, dazzle.Symbol},
		{DoubtOffer, gamedata.OfferKey(loriJameson, lifeSupport)},
		{DoubtMaterial, "tg_abrasion03"},
	}
	for _, w := range want {
		if got[w] != 1 {
			t.Errorf("doubt %v reported %d times; want once", w, got[w])
		}
	}
	if len(r.Doubts) != len(want) {
		t.Errorf("doubts = %+v; want exactly %d", r.Doubts, len(want))
	}

	// A plan of rows none of which is in doubt reports none.
	clean := mustPlan(t, ep2(t), scenarioStandings(), nil)
	if len(clean.Doubts) != 0 {
		t.Errorf("doubts of EP2 = %+v; want none", clean.Doubts)
	}
}

func TestNeedsAgreesWithPlan(t *testing.T) {
	plans := map[string][]Entry{
		"EP1": ep1(t),
		"EP2": ep2(t),
		"effects_and_shared": append(ep2(t), Entry{
			Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 3, Effect: effect(t, "special_fsd_heavy"),
		}),
		"no_recipe": {{Group: fuelScoop, Blueprint: blueprint(t, fuelScoop, "fuelscoopefficiency"), TargetGrade: 5}},
	}
	// agree compares Needs with Plan, and returns Plan's result.
	agree := func(t *testing.T, entries []Entry, standings map[gamedata.EngineerID]Standing) Result {
		t.Helper()
		r := mustPlan(t, entries, standings, map[string]int{"iron": 3})
		fromPlan := map[string]int{}
		for _, m := range r.Materials {
			fromPlan[m.Material.Symbol] = m.Need
		}
		needs, estimate, marked, err := Needs(entries, standings)
		if err != nil {
			t.Fatal(err)
		}
		if marked != r.GradesMarked {
			t.Errorf("Needs counts %d grades marked; Plan counts %d", marked, r.GradesMarked)
		}
		if estimate != r.Estimate {
			t.Errorf("Needs says estimate %t; Plan says %t", estimate, r.Estimate)
		}
		if !reflect.DeepEqual(needs, fromPlan) {
			t.Errorf("Needs = %v; Plan's needs = %v", needs, fromPlan)
		}
		if len(needs) == 0 {
			t.Error("the plan needs nothing; the comparison looks at nothing")
		}
		return r
	}
	for name, entries := range plans {
		t.Run(name, func(t *testing.T) {
			if r := agree(t, entries, everyoneAt5()); r.Estimate || r.GradesMarked != 0 {
				t.Errorf("estimate %t, %d marked; want an exact plan at rank 5", r.Estimate, r.GradesMarked)
			}
		})
	}
	t.Run("ranks_that_rise", func(t *testing.T) {
		entries := []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, nil)}
		if r := agree(t, entries, at(map[gamedata.EngineerID]int{felicityFarseer: 3})); !r.Estimate || r.GradesMarked != 0 || r.RollsTotal != 37 {
			t.Errorf("estimate %t, %d marked, %d rolls; want an estimate of 37 rolls, none marked", r.Estimate, r.GradesMarked, r.RollsTotal)
		}
	})
	t.Run("grades_marked", func(t *testing.T) {
		entries := []Entry{rangeTo(t, 4, fittedAt("FrameShiftDrive", 3, 0.8))}
		if r := agree(t, entries, at(map[gamedata.EngineerID]int{felicityFarseer: 1})); !r.Estimate || r.GradesMarked != 2 {
			t.Errorf("estimate %t, %d marked; want an estimate with two marked", r.Estimate, r.GradesMarked)
		}
	})
	t.Run("ranks_not_known", func(t *testing.T) {
		for name, standings := range map[string]map[gamedata.EngineerID]Standing{
			"no_standings": nil, "no_rank_given": at(map[gamedata.EngineerID]int{felicityFarseer: 0}),
		} {
			if r := agree(t, []Entry{rangeTo(t, 1, nil)}, standings); !r.Estimate {
				t.Errorf("%s: estimate = false; want true", name)
			}
		}
	})
	t.Run("same_error", func(t *testing.T) {
		bad := []Entry{{Group: cellBank, Blueprint: blueprint(t, cellBank, "shieldcellbankrapid"), TargetGrade: 5}}
		_, planErr := Plan(bad, nil, nil)
		needs, estimate, marked, needsErr := Needs(bad, nil)
		if planErr == nil || needsErr == nil || planErr.Error() != needsErr.Error() || needs != nil || estimate || marked != 0 {
			t.Errorf("Plan err %v, Needs err %v, %v, %t and %d; want the same error and nothing else", planErr, needsErr, needs, estimate, marked)
		}
	})
}

// deepCopy copies a value through JSON, which every argument of Plan
// survives whole.
func deepCopy[T any](t *testing.T, v T) T {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestPlanChangesNoArgument(t *testing.T) {
	entries := append(ep1(t), ep2(t)...)
	entries[1].Engineer = engineer(t, professorPalin)
	standings := scenarioStandings()
	holdings := map[string]int{"Phosphorus": 3, "iron": 0}

	wantEntries, wantStandings, wantHoldings := deepCopy(t, entries), deepCopy(t, standings), deepCopy(t, holdings)

	first := mustPlan(t, entries, standings, holdings)
	second := mustPlan(t, entries, standings, holdings)
	if !reflect.DeepEqual(first, second) {
		t.Error("two calls with the same arguments gave different results")
	}
	if _, _, _, err := Needs(entries, standings); err != nil {
		t.Fatal(err)
	}

	// The result shares no slice with the arguments: changing it changes
	// none of them.
	for i := range first.Entries {
		for j := range first.Entries[i].Grades {
			for k := range first.Entries[i].Grades[j].Materials {
				first.Entries[i].Grades[j].Materials[k].Count = -1
			}
		}
		if f := first.Entries[i].Effect; f != nil {
			for k := range f.Materials {
				f.Materials[k].Count = -1
			}
		}
		if e := first.Entries[i].Engineer; e != nil {
			e.Name = "changed"
		}
	}

	if !reflect.DeepEqual(entries, wantEntries) {
		t.Error("Plan changed its entries")
	}
	if !reflect.DeepEqual(standings, wantStandings) {
		t.Error("Plan changed its standings")
	}
	if !reflect.DeepEqual(holdings, wantHoldings) {
		t.Error("Plan changed its holdings")
	}
	if third := mustPlan(t, entries, standings, holdings); !reflect.DeepEqual(third, second) {
		t.Error("a later call gave a different result after the first result was changed")
	}
}

func TestPlanErrors(t *testing.T) {
	fsdBp := blueprint(t, fsd, "fsdlongrange")
	ok := Entry{Group: fsd, Blueprint: fsdBp, TargetGrade: 1}

	t.Run("no_entries", func(t *testing.T) {
		_, err := Plan(nil, nil, nil)
		var size *PlanSizeError
		if !errors.As(err, &size) || size.Entries != 0 || size.Max != MaxPlanEntries || size.Error() == "" {
			t.Errorf("err = %v; want a PlanSizeError of 0", err)
		}
	})

	t.Run("too_many_entries", func(t *testing.T) {
		entries := make([]Entry, MaxPlanEntries+1)
		for i := range entries {
			entries[i] = ok
		}
		_, err := Plan(entries, everyoneAt5(), nil)
		var size *PlanSizeError
		if !errors.As(err, &size) || size.Entries != MaxPlanEntries+1 {
			t.Errorf("err = %v; want a PlanSizeError", err)
		}
		mustPlan(t, entries[:MaxPlanEntries], everyoneAt5(), nil)
	})

	invalid := func(t *testing.T, entries []Entry, entry int, field Field, problem Problem) *InvalidEntryError {
		t.Helper()
		_, err := Plan(entries, everyoneAt5(), nil)
		var bad *InvalidEntryError
		if !errors.As(err, &bad) {
			t.Fatalf("err = %v; want an InvalidEntryError", err)
		}
		if bad.Entry != entry || bad.Field != field || bad.Problem != problem || bad.EntryIndex() != entry || bad.EntryField() != field || bad.Error() == "" {
			t.Errorf("err = %+v; want entry %d, %s, %s", bad, entry, field, problem)
		}
		return bad
	}

	t.Run("unknown_group", func(t *testing.T) {
		invalid(t, []Entry{{Group: "warp_core", Blueprint: fsdBp, TargetGrade: 1}}, 0, FieldGroup, ProblemUnknownGroup)
	})

	t.Run("blueprint_not_for_group", func(t *testing.T) {
		bad := invalid(t, []Entry{ok, {Group: thrusters, Blueprint: fsdBp, TargetGrade: 1}}, 1, FieldBlueprint, ProblemNotForGroup)
		if !slices.Contains(bad.Choices, "Dirty Drive Tuning") {
			t.Errorf("choices = %v; want the thrusters' blueprints", bad.Choices)
		}
	})

	t.Run("target_grade_out_of_range", func(t *testing.T) {
		for _, g := range []int{0, -1, MaxGrade + 1} {
			invalid(t, []Entry{{Group: fsd, Blueprint: fsdBp, TargetGrade: g}}, 0, FieldTargetGrade, ProblemGradeOutOfRange)
		}
	})

	t.Run("effect_not_for_group", func(t *testing.T) {
		bad := invalid(t, []Entry{{Group: fsd, Blueprint: fsdBp, TargetGrade: 1, Effect: effect(t, "special_engine_overloaded")}}, 0, FieldEffect, ProblemNotForGroup)
		if !slices.Contains(bad.Choices, "Mass Manager") {
			t.Errorf("choices = %v; want the frame shift drive's effects", bad.Choices)
		}
	})

	t.Run("no_engineer_offers_the_grade", func(t *testing.T) {
		// No engineer offers shield cell banks above grade 4.
		b := madeUp("a", []gamedata.ModuleGroup{cellBank}, map[int][]gamedata.Ingredient{5: {ing("iron", 1)}})
		_, err := Plan([]Entry{{Group: cellBank, Blueprint: b, TargetGrade: 5}}, everyoneAt5(), nil)
		var none *NoEngineerOffersError
		if !errors.As(err, &none) || none.HighestOffered != 4 || none.TargetGrade != 5 || none.Group != cellBank {
			t.Fatalf("err = %v; want a NoEngineerOffersError, highest offered 4", err)
		}
		if none.EntryIndex() != 0 || none.EntryField() != FieldTargetGrade || none.Error() == "" {
			t.Errorf("err names entry %d, field %s", none.EntryIndex(), none.EntryField())
		}
	})

	t.Run("first_entry_in_error_is_reported", func(t *testing.T) {
		entries := []Entry{ok, {Group: fsd, Blueprint: fsdBp, TargetGrade: 9}, {Group: "warp_core", Blueprint: fsdBp, TargetGrade: 1}}
		invalid(t, entries, 1, FieldTargetGrade, ProblemGradeOutOfRange)
	})
}

// checkEntryPlan checks the rolls by grade, the marks, the estimate and what to
// do first of one entry's plan.
func checkEntryPlan(t *testing.T, what string, e EntryResult, rolls, marked []int, estimate bool, doFirst int, extra []ExtraRolls) {
	t.Helper()
	if got := rollsOf(e.Grades); !slices.Equal(got, rolls) {
		t.Errorf("%s: rolls = %v; want %v", what, got, rolls)
	}
	if got := markedOf(e.Grades); !slices.Equal(got, marked) {
		t.Errorf("%s: marked = %v; want %v", what, got, marked)
	}
	if e.Estimate != estimate {
		t.Errorf("%s: estimate = %t; want %t", what, e.Estimate, estimate)
	}
	if e.DoFirst != doFirst {
		t.Errorf("%s: DoFirst = %d; want %d", what, e.DoFirst, doFirst)
	}
	if !slices.Equal(e.ExtraRolls, extra) {
		t.Errorf("%s: ExtraRolls = %v; want %v", what, e.ExtraRolls, extra)
	}
}

// TestRankRiseFigures holds the figures worked out by hand for plans of one
// kind of module with one engineer.
func TestRankRiseFigures(t *testing.T) {
	const third = 0.333333
	type entry struct {
		from     int // the grade fitted; 0 for a kind of module
		progress float64
		to       int
		rolls    []int
		estimate bool
		marked   []int
		doFirst  int
		extra    []ExtraRolls
	}
	const notKnown = 0
	rows := []struct {
		name    string
		rank    int
		entries []entry
		total   int
	}{
		{"a", 1, []entry{{to: 5, rolls: []int{5, 5, 5, 5, 5}, estimate: true}, {to: 5, rolls: []int{1, 2, 3, 4, 5}, estimate: true}}, 40},
		{"b", 1, []entry{{to: 3, rolls: []int{5, 5, 5}, estimate: true}, {to: 5, rolls: []int{2, 3, 4, 5, 5}, estimate: true}}, 34},
		{"c", 1, []entry{{to: 5, rolls: []int{5, 5, 5, 5, 5}, estimate: true}, {to: 3, rolls: []int{1, 2, 3}, estimate: true}}, 31},
		{"d", 3, []entry{{to: 5, rolls: []int{3, 4, 5, 5, 5}, estimate: true}, {to: 5, rolls: []int{1, 2, 3, 4, 5}, estimate: true}}, 37},
		{"e", 5, []entry{{to: 5, rolls: []int{1, 2, 3, 4, 5}}, {to: 5, rolls: []int{1, 2, 3, 4, 5}}}, 30},
		{"f", 3, []entry{{from: 3, progress: third, to: 5, rolls: []int{4, 5, 5}, estimate: true}}, 14},
		{"g", 4, []entry{{from: 3, progress: third, to: 5, rolls: []int{3, 5, 5}, estimate: true}}, 13},
		{"h", notKnown, []entry{{from: 3, progress: third, to: 5, rolls: []int{4, 5, 5}, estimate: true, marked: []int{3}, extra: []ExtraRolls{{1, 3}, {2, 3}}}}, 14},
		{"i", 3, []entry{{from: 3, progress: 1, to: 5, rolls: []int{5, 5}, estimate: true, marked: []int{4}, extra: []ExtraRolls{{3, 3}}}}, 10},
		{"j", 1, []entry{{from: 4, progress: 1, to: 5, rolls: []int{5}, estimate: true, marked: []int{5}, extra: []ExtraRolls{{1, 3}, {2, 3}, {3, 3}, {4, 3}}}}, 5},
		{"j_not_known", notKnown, []entry{{from: 4, progress: 1, to: 5, rolls: []int{5}, estimate: true, marked: []int{5}, extra: []ExtraRolls{{1, 3}, {2, 3}, {3, 3}, {4, 3}}}}, 5},
		{"k", 4, []entry{{from: 4, progress: 0.6, to: 5, rolls: []int{2, 5}, estimate: true, marked: []int{5}, extra: []ExtraRolls{{4, 1}}}}, 7},
		{"l", 1, []entry{{from: 3, progress: 0.8, to: 4, rolls: []int{1, 5}, estimate: true, marked: []int{3, 4}, extra: []ExtraRolls{{1, 3}, {2, 3}, {3, 2}}}}, 6},
		{"m", 3, []entry{{from: 3, progress: 1, to: 5, rolls: []int{5, 5}, estimate: true, marked: []int{4}, doFirst: 1}, {to: 3, rolls: []int{1, 2, 3}, estimate: true}}, 16},
		{"n", 3, []entry{{to: 3, rolls: []int{3, 4, 5}}, {from: 3, progress: 1, to: 5, rolls: []int{5, 5}, estimate: true}}, 22},
		{"o", 3, []entry{{to: 3, rolls: []int{3, 4, 5}}}, 12},
		{"p", 1, []entry{{to: 1, rolls: []int{5}}}, 5},
		{"q", notKnown, []entry{{to: 1, rolls: []int{5}, estimate: true}}, 5},
		{"r", 3, []entry{{from: 3, progress: 0.8, to: 3, rolls: []int{1}}, {to: 2, rolls: []int{3, 4}, estimate: true}}, 8},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			// A rank not known is any of three: an engineer named and not
			// unlocked, one unlocked with no rank, and none to name.
			type way struct {
				name      string
				named     *gamedata.Engineer
				standings map[gamedata.EngineerID]Standing
			}
			ways := []way{{"unlocked", nil, at(map[gamedata.EngineerID]int{felicityFarseer: row.rank})}}
			if row.rank == notKnown {
				ways[0].name = "no rank given"
				ways = append(ways, way{"not unlocked", engineer(t, felicityFarseer), nil}, way{"none to name", nil, nil})
			}
			for _, w := range ways {
				var entries []Entry
				estimate := false
				for i, e := range row.entries {
					var f *Fitted
					if e.from > 0 {
						f = fittedAt(fmt.Sprintf("Slot%d", i), e.from, e.progress)
					}
					entry := rangeTo(t, e.to, f)
					entry.Engineer = w.named
					entries = append(entries, entry)
					estimate = estimate || e.estimate
				}
				r := mustPlan(t, entries, w.standings, nil)
				for i, e := range row.entries {
					checkEntryPlan(t, fmt.Sprintf("%s, entry %d", w.name, i), r.Entries[i], e.rolls, e.marked, e.estimate, e.doFirst, e.extra)
				}
				if r.RollsTotal != row.total || r.Estimate != estimate {
					t.Errorf("%s: total %d, estimate %t; want %d, %t", w.name, r.RollsTotal, r.Estimate, row.total, estimate)
				}
			}
		})
	}
}

// checkRolls checks the rolls by grade of each entry of a result, and that the
// total is their sum with the effects'.
func checkRolls(t *testing.T, r Result, want ...[]int) {
	t.Helper()
	total := 0
	for i, w := range want {
		e := r.Entries[i]
		if got := rollsOf(e.Grades); !slices.Equal(got, w) {
			t.Errorf("entry %d: rolls = %v; want %v", i, got, w)
		}
		sum := 0
		for _, n := range w {
			sum += n
		}
		if e.Effect != nil {
			sum += e.Effect.Rolls
		}
		if e.Rolls != sum {
			t.Errorf("entry %d: Rolls = %d; want %d", i, e.Rolls, sum)
		}
		total += sum
	}
	if r.RollsTotal != total {
		t.Errorf("RollsTotal = %d; want %d", r.RollsTotal, total)
	}
}

func TestRankRisesAlongThePlan(t *testing.T) {
	farseerAt := func(rank int) map[gamedata.EngineerID]Standing {
		return at(map[gamedata.EngineerID]int{felicityFarseer: rank})
	}
	fromRank1, atRank5 := []int{5, 5, 5, 5, 5}, []int{1, 2, 3, 4, 5}
	named := func(e Entry, id gamedata.EngineerID) Entry {
		e.Engineer = engineer(t, id)
		return e
	}

	t.Run("two_modules_from_rank_1", func(t *testing.T) {
		checkRolls(t, mustPlan(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, nil)}, farseerAt(1), nil), fromRank1, atRank5)
	})
	t.Run("grade_3_then_grade_5", func(t *testing.T) {
		checkRolls(t, mustPlan(t, []Entry{rangeTo(t, 3, nil), rangeTo(t, 5, nil)}, farseerAt(1), nil), []int{5, 5, 5}, []int{2, 3, 4, 5, 5})
	})
	t.Run("grade_5_then_grade_3", func(t *testing.T) {
		checkRolls(t, mustPlan(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 3, nil)}, farseerAt(1), nil), fromRank1, []int{1, 2, 3})
	})
	t.Run("two_modules_from_rank_3", func(t *testing.T) {
		checkRolls(t, mustPlan(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, nil)}, farseerAt(3), nil), []int{3, 4, 5, 5, 5}, atRank5)
	})

	t.Run("a_rise_inside_a_grade", func(t *testing.T) {
		// From a third, three rolls of a fifth make 0.93, the rank rises, and
		// one roll of a quarter fills grade 3.
		r := mustPlan(t, []Entry{rangeTo(t, 5, fittedAt("FrameShiftDrive", 3, 0.333333))}, farseerAt(3), nil)
		checkRolls(t, r, []int{4, 5, 5})
		if g := r.Entries[0].Grades[0]; g.Rank != 3 || g.GradeRolls != 5 {
			t.Errorf("grade 3 = %+v; want rank 3 and five rolls in all, as at its first roll", g)
		}
		// The step of the new rank counts: from 0.15 at rank 4, three rolls
		// make 0.75 and one of a quarter at rank 5 fills grade 4, which would
		// take five at rank 4.
		r = mustPlan(t, []Entry{rangeTo(t, 4, fittedAt("FrameShiftDrive", 4, 0.15))}, farseerAt(4), nil)
		checkRolls(t, r, []int{4})
		if !r.Estimate {
			t.Error("estimate = false; want true: the rise saves a roll")
		}
	})

	t.Run("rank_5_never_rises", func(t *testing.T) {
		r := mustPlan(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, nil), rangeTo(t, 5, nil)}, farseerAt(5), nil)
		checkRolls(t, r, atRank5, atRank5, atRank5)
		for i, e := range r.Entries {
			for _, g := range e.Grades {
				if g.Rank != 5 {
					t.Errorf("entry %d, grade %d: rank %d; want 5", i, g.Grade, g.Rank)
				}
			}
		}
	})

	t.Run("lower_grades_and_effects_count_for_nothing", func(t *testing.T) {
		// Seven rolls of grades 1 and 2 at rank 3, then two of grade 3 and an
		// effect: one short of a rise, so the last entry is still at rank 3.
		withEffect := rangeTo(t, 3, fittedAt("FrameShiftDrive", 3, 0.6))
		withEffect.Effect = effect(t, "special_fsd_heavy")
		r := mustPlan(t, []Entry{rangeTo(t, 2, nil), withEffect, rangeTo(t, 2, nil)}, farseerAt(3), nil)
		checkRolls(t, r, []int{3, 4}, []int{2}, []int{3, 4})
	})

	t.Run("two_engineers_count_apart", func(t *testing.T) {
		dirty := Entry{Group: thrusters, Blueprint: blueprint(t, thrusters, "enginedirty"), TargetGrade: 5}
		r := mustPlan(t, []Entry{rangeTo(t, 5, nil), dirty, rangeTo(t, 5, nil), dirty},
			at(map[gamedata.EngineerID]int{felicityFarseer: 1, professorPalin: 3}), nil)
		checkRolls(t, r, fromRank1, []int{3, 4, 5, 5, 5}, atRank5, atRank5)
	})

	t.Run("named_and_assumed_count_together", func(t *testing.T) {
		for _, entries := range [][]Entry{
			{named(rangeTo(t, 5, nil), felicityFarseer), rangeTo(t, 5, nil)},
			{rangeTo(t, 5, nil), named(rangeTo(t, 5, nil), felicityFarseer)},
		} {
			checkRolls(t, mustPlan(t, entries, farseerAt(1), nil), fromRank1, atRank5)
		}
		// Who is assumed is decided by the ranks now: the rolls with one do
		// not make the other the lower ranked.
		r := mustPlan(t, []Entry{named(rangeTo(t, 5, nil), elviraMartuuk), rangeTo(t, 5, nil)},
			at(map[gamedata.EngineerID]int{felicityFarseer: 3, elviraMartuuk: 2}), nil)
		checkRolls(t, r, []int{4, 5, 5, 5, 5}, []int{3, 4, 5, 5, 5})
		if got := r.Entries[1].Engineer; got == nil || got.ID != felicityFarseer {
			t.Errorf("engineer assumed = %+v; want Felicity Farseer", got)
		}
	})

	t.Run("not_unlocked_counts_from_rank_1", func(t *testing.T) {
		// The rank of an engineer not unlocked is not read.
		standings := map[gamedata.EngineerID]Standing{elviraMartuuk: {Unlocked: false, Rank: 4}, felicityFarseer: {Unlocked: true, Rank: 5}}
		e := named(rangeTo(t, 5, nil), elviraMartuuk)
		r := mustPlan(t, []Entry{e, e}, standings, nil)
		checkRolls(t, r, fromRank1, atRank5)
		if x := r.Entries[0]; x.EngineerUnlocked || x.EngineerRank != 0 {
			t.Errorf("unlocked %t at rank %d; want locked at 0", x.EngineerUnlocked, x.EngineerRank)
		}
	})

	t.Run("no_rank_given_counts_from_rank_1", func(t *testing.T) {
		r := mustPlan(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, nil)}, farseerAt(0), nil)
		checkRolls(t, r, fromRank1, atRank5)
		if x := r.Entries[0]; !x.EngineerUnlocked || x.EngineerRank != 0 {
			t.Errorf("unlocked %t at rank %d; want unlocked at 0, the rank not known", x.EngineerUnlocked, x.EngineerRank)
		}
	})

	t.Run("no_engineer_counts_alone", func(t *testing.T) {
		r := mustPlan(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, nil)}, nil, nil)
		checkRolls(t, r, fromRank1, fromRank1)
	})

	t.Run("materials_follow_the_rolls", func(t *testing.T) {
		// One material for each grade, one of it a roll.
		b := madeUp("a", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{
			1: {ing("iron", 1)}, 2: {ing("nickel", 1)}, 3: {ing("arsenic", 1)}, 4: {ing("carbon", 1)}, 5: {ing("phosphorus", 1)},
		})
		e := Entry{Group: fsd, Blueprint: b, TargetGrade: 5}
		r := mustPlan(t, []Entry{e, e}, farseerAt(1), nil)
		for symbol, want := range map[string]int{"iron": 6, "nickel": 7, "arsenic": 8, "carbon": 9, "phosphorus": 10} {
			if m := material(t, r, symbol); m.Need != want {
				t.Errorf("need of %s = %d; want %d", symbol, m.Need, want)
			}
		}
	})
}

func TestEstimate(t *testing.T) {
	farseerAt := func(rank int) map[gamedata.EngineerID]Standing {
		return at(map[gamedata.EngineerID]int{felicityFarseer: rank})
	}
	check := func(t *testing.T, entries []Entry, standings map[gamedata.EngineerID]Standing, want ...bool) {
		t.Helper()
		r := mustPlan(t, entries, standings, nil)
		for i, w := range want {
			if r.Entries[i].Estimate != w {
				t.Errorf("entry %d: estimate = %t; want %t", i, r.Entries[i].Estimate, w)
			}
		}
		if any := slices.Contains(want, true); r.Estimate != any {
			t.Errorf("the plan's estimate = %t; want %t", r.Estimate, any)
		}
	}

	t.Run("rank_5_is_exact", func(t *testing.T) {
		check(t, []Entry{rangeTo(t, 5, nil), rangeTo(t, 5, fittedAt("FrameShiftDrive", 3, 0.333333))}, farseerAt(5), false, false)
	})
	t.Run("a_rise_that_changes_no_count_is_exact", func(t *testing.T) {
		check(t, []Entry{rangeTo(t, 3, nil)}, farseerAt(3), false)
	})
	t.Run("a_rise_affects_a_later_entry", func(t *testing.T) {
		check(t, []Entry{rangeTo(t, 3, nil), rangeTo(t, 1, nil)}, farseerAt(3), false, true)
	})
	t.Run("a_grade_above_the_rank", func(t *testing.T) {
		check(t, []Entry{rangeTo(t, 4, nil)}, farseerAt(3), true)
		// Marked or not.
		check(t, []Entry{rangeTo(t, 4, fittedAt("FrameShiftDrive", 3, 1))}, farseerAt(3), true)
	})
	t.Run("a_rank_that_may_rise_sooner", func(t *testing.T) {
		// One roll of grade 3 raises no rank by the rule, and does when two
		// were made before the plan.
		check(t, []Entry{rangeTo(t, 3, fittedAt("FrameShiftDrive", 3, 0.8)), rangeTo(t, 2, nil)}, farseerAt(3), false, true)
	})
	t.Run("no_rank_marks_even_grade_1", func(t *testing.T) {
		e := rangeTo(t, 1, nil)
		check(t, []Entry{e}, farseerAt(1), false)
		check(t, []Entry{e}, farseerAt(0), true)
		check(t, []Entry{e}, nil, true)
		e.Engineer = engineer(t, elviraMartuuk)
		check(t, []Entry{e}, farseerAt(5), true)
	})
	t.Run("effects_alone_are_exact", func(t *testing.T) {
		e := rangeTo(t, 5, fittedAt("FrameShiftDrive", 5, 1))
		e.Effect = effect(t, "special_fsd_heavy")
		for _, standings := range []map[gamedata.EngineerID]Standing{nil, farseerAt(0), farseerAt(2)} {
			check(t, []Entry{e}, standings, false)
		}
		// One entry with a grade to do makes the plan an estimate, and not
		// the entry of the effect alone.
		check(t, []Entry{e, rangeTo(t, 1, nil)}, nil, false, true)
	})
	t.Run("one_roll_made_before_changes_no_exact_count", func(t *testing.T) {
		// The estimate compares none and two such rolls made before the plan;
		// the case between them must agree wherever those two do.
		exact := 0
		for _, p := range generatedPlans(t, 5000) {
			r := mustPlan(t, p.entries, p.standings, nil)
			for i, c := range countJobs(jobsOf(p.entries, r), 1) {
				if r.Entries[i].Estimate {
					continue
				}
				exact++
				var got []int
				for _, g := range c.grades {
					got = append(got, g.rolls)
				}
				if want := rollsOf(r.Entries[i].Grades); !slices.Equal(got, want) {
					t.Fatalf("%s: entry %d is exact at %v, and takes %v with one roll made before", p, i, want, got)
				}
			}
		}
		if exact == 0 {
			t.Error("no entry was exact; the check looks at nothing")
		}
	})
}

// jobsOf are the jobs a planned result was counted from.
func jobsOf(entries []Entry, r Result) []job {
	out := make([]job, len(entries))
	for i, e := range entries {
		out[i] = job{start: r.Entries[i].Start, target: e.TargetGrade, rank: r.Entries[i].EngineerRank}
		if en := r.Entries[i].Engineer; en != nil {
			out[i].engineer = &en.ID
		}
	}
	return out
}

// generatedPlan is a plan made up by generatedPlans.
type generatedPlan struct {
	entries   []Entry
	standings map[gamedata.EngineerID]Standing
}

// String gives what a failure needs to be made again by hand.
func (p generatedPlan) String() string {
	s := fmt.Sprintf("standings %v:", p.standings)
	for _, e := range p.entries {
		s += fmt.Sprintf(" [%s to %d", e.Group, e.TargetGrade)
		if e.Engineer != nil {
			s += " with " + e.Engineer.Name
		}
		if e.Fitted != nil {
			s += fmt.Sprintf(" from %d at %v in %s", e.Fitted.Grade, e.Fitted.Progress, e.Fitted.Slot)
		}
		s += "]"
	}
	return s
}

// generatedPlans makes up plans of one to five entries on two kinds of module,
// with ranks of 0 to 5 and starts of every kind, the same ones at each run.
func generatedPlans(t *testing.T, n int) []generatedPlan {
	t.Helper()
	rng := rand.New(rand.NewSource(47))
	kinds := []struct {
		group     gamedata.ModuleGroup
		blueprint gamedata.Blueprint
		engineers []gamedata.EngineerID // each offers it to grade 5
	}{
		{fsd, blueprint(t, fsd, "fsdlongrange"), []gamedata.EngineerID{felicityFarseer, elviraMartuuk}},
		{thrusters, blueprint(t, thrusters, "enginedirty"), []gamedata.EngineerID{professorPalin, melBrandon}},
	}
	progress := []float64{0, 0.2, 0.25, 0.333333, 0.4, 0.5, 0.6, 0.666667, 0.75, 0.8, 0.85, 1}
	out := make([]generatedPlan, n)
	for i := range out {
		p := generatedPlan{standings: map[gamedata.EngineerID]Standing{}}
		for _, k := range kinds {
			for _, id := range k.engineers {
				if rng.Intn(3) > 0 {
					p.standings[id] = Standing{Unlocked: true, Rank: rng.Intn(MaxRank + 1)}
				}
			}
		}
		for range 1 + rng.Intn(5) {
			// Most entries are of the first kind, so that they share an
			// engineer often.
			k := kinds[max(rng.Intn(4)-2, 0)]
			e := Entry{Group: k.group, Blueprint: k.blueprint, TargetGrade: 1 + rng.Intn(MaxGrade)}
			if rng.Intn(3) == 0 {
				e.Engineer = engineer(t, k.engineers[rng.Intn(2)])
			}
			if rng.Intn(2) == 0 {
				e.Fitted = &Fitted{
					Slot: fmt.Sprintf("%s%d", k.group, rng.Intn(4)), BlueprintKey: k.blueprint.Key,
					Grade: 1 + rng.Intn(MaxGrade), Progress: progress[rng.Intn(len(progress))], EffectKnown: true, Known: true,
				}
			}
			p.entries = append(p.entries, e)
		}
		out[i] = p
	}
	return out
}

// rollByRoll counts the rolls of a plan apart from the planner's own count: it
// makes one roll at a time and keeps each engineer's rank. After each roll that
// raises no rank by the rule it asks sooner whether the rank rises anyway.
func rollByRoll(entries []Entry, r Result, sooner func() bool) []int {
	type standing struct{ rank, made int }
	reached := map[gamedata.EngineerID]*standing{}
	out := make([]int, len(entries))
	for i, e := range entries {
		x := r.Entries[i]
		s := &standing{rank: max(x.EngineerRank, 1)}
		if x.Engineer != nil {
			if reached[x.Engineer.ID] == nil {
				reached[x.Engineer.ID] = s
			}
			s = reached[x.Engineer.ID]
		}
		progress := x.Start.Progress
		for grade := x.Start.Grade; grade <= e.TargetGrade; grade++ {
			for progress < 1-ProgressTolerance {
				if grade > s.rank {
					*s = standing{rank: grade}
				}
				progress += 1 / float64(5-s.rank+grade)
				out[i]++
				if grade == s.rank {
					s.made++
				}
				if s.rank < 5 && (s.made == 3 || sooner()) {
					*s = standing{rank: s.rank + 1}
				}
			}
			progress = 0
		}
	}
	return out
}

func TestSoonerRiseNeverTakesMore(t *testing.T) {
	count := func(j job, from rankCount) int {
		c, _ := countJob(j, from)
		n := 0
		for _, g := range c.grades {
			n += g.rolls
		}
		return n
	}

	t.Run("one_entry", func(t *testing.T) {
		// Every count of an engineer, from the lowest: each is further on than
		// the one before it.
		var froms []rankCount
		for rank := 1; rank <= MaxRank; rank++ {
			for made := range RankRiseRolls {
				froms = append(froms, rankCount{rank: rank, made: made})
			}
		}
		checked := 0
		for grade := 1; grade <= MaxGrade; grade++ {
			for target := grade; target <= MaxGrade; target++ {
				for p := 0; p <= 60; p++ {
					j := job{start: Start{Grade: grade, Progress: float64(p) / 60}, target: target}
					for i := 1; i < len(froms); i++ {
						checked++
						if before, further := count(j, froms[i-1]), count(j, froms[i]); further > before {
							t.Fatalf("grade %d at %d/60 to %d: %d rolls from %+v and %d from %+v", grade, p, target, before, froms[i-1], further, froms[i])
						}
					}
				}
			}
		}
		if checked == 0 {
			t.Error("nothing was checked")
		}
	})

	t.Run("generated_plans", func(t *testing.T) {
		rng := rand.New(rand.NewSource(3))
		fewer := 0
		for _, p := range generatedPlans(t, 5000) {
			r := mustPlan(t, p.entries, p.standings, nil)
			var planned []int
			for _, e := range r.Entries {
				planned = append(planned, e.Rolls)
			}
			if got := rollByRoll(p.entries, r, func() bool { return false }); !slices.Equal(got, planned) {
				t.Fatalf("%s: Plan counts %v; roll by roll it is %v", p, planned, got)
			}
			for range 4 {
				got := rollByRoll(p.entries, r, func() bool { return rng.Intn(4) == 0 })
				for i := range got {
					if got[i] > planned[i] {
						t.Fatalf("%s: with a rank that rises sooner the entries take %v; Plan counts %v", p, got, planned)
					}
					if got[i] < planned[i] {
						fewer++
					}
				}
			}
		}
		if fewer == 0 {
			t.Error("no sooner rise took fewer rolls; the check looks at nothing")
		}
	})
}

func TestExtraRolls(t *testing.T) {
	farseerAt := func(rank int) map[gamedata.EngineerID]Standing {
		return at(map[gamedata.EngineerID]int{felicityFarseer: rank})
	}
	check := func(t *testing.T, e Entry, rank int, want ...ExtraRolls) {
		t.Helper()
		r := mustPlan(t, []Entry{e}, farseerAt(rank), nil)
		if got := r.Entries[0]; !slices.Equal(got.ExtraRolls, want) || got.DoFirst != 0 {
			t.Errorf("ExtraRolls = %v, DoFirst = %d; want %v and none", got.ExtraRolls, got.DoFirst, want)
		}
	}

	t.Run("a_full_grade_at_the_rank", func(t *testing.T) {
		check(t, rangeTo(t, 5, fittedAt("FrameShiftDrive", 3, 1)), 3, ExtraRolls{Grade: 3, Rolls: 3})
	})
	t.Run("part_of_the_rolls_are_the_entrys_own", func(t *testing.T) {
		check(t, rangeTo(t, 5, fittedAt("FrameShiftDrive", 4, 0.6)), 4, ExtraRolls{Grade: 4, Rolls: 1})
	})
	t.Run("several_ranks", func(t *testing.T) {
		check(t, rangeTo(t, 5, fittedAt("FrameShiftDrive", 4, 1)), 1,
			ExtraRolls{Grade: 1, Rolls: 3}, ExtraRolls{Grade: 2, Rolls: 3}, ExtraRolls{Grade: 3, Rolls: 3}, ExtraRolls{Grade: 4, Rolls: 3})
	})
	t.Run("two_grades_marked", func(t *testing.T) {
		check(t, rangeTo(t, 4, fittedAt("FrameShiftDrive", 3, 0.8)), 1,
			ExtraRolls{Grade: 1, Rolls: 3}, ExtraRolls{Grade: 2, Rolls: 3}, ExtraRolls{Grade: 3, Rolls: 2})
	})
	t.Run("rolls_of_an_entry_before_count", func(t *testing.T) {
		// One roll of grade 3 in the entry before leaves two of the three.
		entries := []Entry{rangeTo(t, 3, fittedAt("Slot0", 3, 0.8)), rangeTo(t, 4, fittedAt("Slot1", 3, 1))}
		r := mustPlan(t, entries, farseerAt(3), nil)
		if got, want := r.Entries[1].ExtraRolls, []ExtraRolls{{Grade: 3, Rolls: 2}}; !slices.Equal(got, want) {
			t.Errorf("ExtraRolls = %v; want %v", got, want)
		}
	})
	t.Run("in_no_total", func(t *testing.T) {
		b := madeUp("fsdlongrange", []gamedata.ModuleGroup{fsd}, map[int][]gamedata.Ingredient{
			3: {ing("iron", 1)}, 4: {ing("nickel", 1)}, 5: {ing("arsenic", 1)},
		})
		entries := []Entry{{Group: fsd, Blueprint: b, TargetGrade: 5, Fitted: fittedAt("FrameShiftDrive", 3, 1)}}
		r := mustPlan(t, entries, farseerAt(3), map[string]int{})
		if e := r.Entries[0]; len(e.ExtraRolls) != 1 || e.Rolls != 10 || r.RollsTotal != 10 {
			t.Errorf("extra %v, rolls %d, total %d; want three extra rolls, and 10 without them", e.ExtraRolls, e.Rolls, r.RollsTotal)
		}
		if len(r.Materials) != 2 || material(t, r, "nickel").Need != 5 || material(t, r, "arsenic").Need != 5 {
			t.Errorf("materials = %+v; want five each of grades 4 and 5, and none of grade 3", r.Materials)
		}
		needs, _, _, err := Needs(entries, farseerAt(3))
		if err != nil {
			t.Fatal(err)
		}
		if want := map[string]int{"nickel": 5, "arsenic": 5}; !reflect.DeepEqual(needs, want) {
			t.Errorf("needs = %v; want %v", needs, want)
		}
	})
}

func TestDoFirst(t *testing.T) {
	rank3 := at(map[gamedata.EngineerID]int{felicityFarseer: 3})
	full3 := func() Entry { return rangeTo(t, 5, fittedAt("Slot0", 3, 1)) }
	// check plans the entries and checks what the first says to do first: the
	// entry of a place, or extra rolls when want is 0.
	check := func(t *testing.T, standings map[gamedata.EngineerID]Standing, want int, entries ...Entry) {
		t.Helper()
		e := mustPlan(t, entries, standings, nil).Entries[0]
		if len(markedOf(e.Grades)) == 0 {
			t.Fatal("the first entry has no marked grade; the case shows nothing")
		}
		if e.DoFirst != want || (want == 0) != (len(e.ExtraRolls) > 0) {
			t.Errorf("DoFirst = %d, ExtraRolls = %v; want %d and exactly one of them", e.DoFirst, e.ExtraRolls, want)
		}
	}

	t.Run("a_later_entry_raises_the_rank", func(t *testing.T) {
		check(t, rank3, 1, full3(), rangeTo(t, 3, nil))
		// The first that does, not the next one: a grade 2 raises nothing.
		check(t, rank3, 2, full3(), rangeTo(t, 2, nil), rangeTo(t, 3, nil), rangeTo(t, 5, nil))
		check(t, rank3, 0, full3(), rangeTo(t, 2, nil))
	})

	t.Run("done_first_nothing_is_marked", func(t *testing.T) {
		r := mustPlan(t, []Entry{rangeTo(t, 3, nil), full3()}, rank3, nil)
		if r.GradesMarked != 0 {
			t.Errorf("GradesMarked = %d; want none in the other order", r.GradesMarked)
		}
		if r.RollsTotal != 22 {
			t.Errorf("RollsTotal = %d; want 22", r.RollsTotal)
		}
	})

	t.Run("an_entry_that_would_be_marked_itself", func(t *testing.T) {
		alike := rangeTo(t, 5, fittedAt("Slot1", 3, 1))
		check(t, rank3, 0, full3(), alike)
		check(t, rank3, 2, full3(), alike, rangeTo(t, 3, nil))
	})

	t.Run("another_engineer", func(t *testing.T) {
		other := rangeTo(t, 3, nil)
		other.Engineer = engineer(t, elviraMartuuk)
		standings := at(map[gamedata.EngineerID]int{felicityFarseer: 3, elviraMartuuk: 2})
		check(t, standings, 0, full3(), other)
		// The same entry with the first one's engineer, named here and assumed
		// there, is the one to do first.
		other.Engineer = engineer(t, felicityFarseer)
		check(t, standings, 1, full3(), other)
	})

	t.Run("the_same_fitted_module", func(t *testing.T) {
		// Another blueprint on the same module starts from nothing, and would
		// raise the rank.
		onSlot := func(slot string) Entry {
			return Entry{Group: fsd, Blueprint: blueprint(t, fsd, "fsdfastboot"), TargetGrade: 3, Fitted: fittedAt(slot, 3, 1)}
		}
		check(t, rank3, 0, full3(), onSlot("Slot0"))
		check(t, rank3, 1, full3(), onSlot("Slot1"))
	})

	t.Run("no_engineer_to_name", func(t *testing.T) {
		check(t, nil, 0, full3(), rangeTo(t, 5, nil))
	})

	t.Run("never_adds_a_mark", func(t *testing.T) {
		moved, extra := 0, 0
		for _, p := range generatedPlans(t, 5000) {
			r := mustPlan(t, p.entries, p.standings, nil)
			for i, e := range r.Entries {
				marked := len(markedOf(e.Grades)) > 0
				if n := len(e.ExtraRolls); (e.DoFirst > 0) != (marked && n == 0) || (n > 0 && !marked) {
					t.Fatalf("%s: entry %d: marked %t, DoFirst %d, ExtraRolls %v; want exactly one of the two when marked", p, i, marked, e.DoFirst, e.ExtraRolls)
				}
				if len(e.ExtraRolls) > 0 {
					extra++
				}
				if e.DoFirst == 0 {
					continue
				}
				if e.DoFirst <= i {
					t.Fatalf("%s: entry %d says to do entry %d first; want a later one", p, i, e.DoFirst)
				}
				moved++
				// places are the entries' old places in the order advised.
				var places []int
				for k := range p.entries {
					if k == i {
						places = append(places, e.DoFirst)
					}
					if k != e.DoFirst {
						places = append(places, k)
					}
				}
				var entries []Entry
				for _, k := range places {
					entries = append(entries, p.entries[k])
				}
				after := mustPlan(t, entries, p.standings, nil)
				for at, k := range places {
					was, is := markedOf(r.Entries[k].Grades), markedOf(after.Entries[at].Grades)
					if (k == i || k == e.DoFirst) && len(is) > 0 {
						t.Fatalf("%s: with entry %d before %d, entry %d is still marked at %v", p, e.DoFirst, i, k, is)
					}
					for _, g := range is {
						if !slices.Contains(was, g) {
							t.Fatalf("%s: with entry %d before %d, grade %d of entry %d gains a mark", p, e.DoFirst, i, g, k)
						}
					}
				}
			}
		}
		if moved == 0 || extra == 0 {
			t.Errorf("%d entries to do first and %d with extra rolls; the check looks at nothing", moved, extra)
		}
	})
}
