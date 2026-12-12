package engineering

import (
	"encoding/json"
	"errors"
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

	t.Run("counted_at_the_lowest_rank", func(t *testing.T) {
		r := mustPlan(t, entries, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), nil)
		e := r.Entries[0]
		// Grades 1 to 3 at rank 3; grades 4 and 5 at ranks 4 and 5.
		if got := rollsOf(e.Grades); !slices.Equal(got, []int{3, 4, 5, 5, 5}) {
			t.Errorf("rolls = %v; want [3 4 5 5 5]", got)
		}
		var ranks []int
		for _, g := range e.Grades {
			ranks = append(ranks, g.Rank)
		}
		if !slices.Equal(ranks, []int{3, 3, 3, 4, 5}) {
			t.Errorf("ranks counted = %v; want [3 3 3 4 5]", ranks)
		}
		if e.EngineerRank != 3 {
			t.Errorf("EngineerRank = %d; want 3", e.EngineerRank)
		}
	})

	t.Run("says_the_rank_must_rise", func(t *testing.T) {
		r := mustPlan(t, entries, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), nil)
		var rise []bool
		for _, g := range r.Entries[0].Grades {
			rise = append(rise, g.RankMustRiseFirst)
		}
		if !slices.Equal(rise, []bool{false, false, false, true, true}) {
			t.Errorf("rank must rise = %v; want only grades 4 and 5", rise)
		}

		// A named engineer not unlocked: every grade waits on the rank.
		named := slices.Clone(entries)
		named[0].Engineer = engineer(t, elviraMartuuk)
		r = mustPlan(t, named, map[gamedata.EngineerID]Standing{elviraMartuuk: {Unlocked: false, Rank: 4}}, nil)
		e := r.Entries[0]
		if e.EngineerUnlocked || e.EngineerRank != 0 {
			t.Errorf("engineer unlocked %t at rank %d; want locked at 0", e.EngineerUnlocked, e.EngineerRank)
		}
		for _, g := range e.Grades {
			if !g.RankMustRiseFirst || g.Rolls != 5 || g.Rank != g.Grade {
				t.Errorf("grade %+v; want counted at its own rank, five rolls, rank must rise", g)
			}
		}
	})
}

func TestGradesAboveTheRankAreCounted(t *testing.T) {
	fsdTo5 := func(f *Fitted, named *gamedata.Engineer) Entry {
		return Entry{Group: fsd, Blueprint: blueprint(t, fsd, "fsdlongrange"), TargetGrade: 5, Fitted: f, Engineer: named}
	}
	// countRise counts the marks of a result's grades, so each case checks
	// the count against the marks it counts.
	countRise := func(r Result) int {
		n := 0
		for _, e := range r.Entries {
			for _, g := range e.Grades {
				if g.RankMustRiseFirst {
					n++
				}
			}
		}
		return n
	}
	cases := []struct {
		name      string
		entries   []Entry
		standings map[gamedata.EngineerID]Standing
		want      int
	}{
		{"none", []Entry{fsdTo5(nil, nil)}, at(map[gamedata.EngineerID]int{felicityFarseer: 5}), 0},
		// Rank 3 with the engineer assumed: grades 4 and 5 are above it.
		{"some", []Entry{fsdTo5(nil, nil)}, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), 2},
		// A named engineer not unlocked: every grade is above the rank.
		{"engineer_not_unlocked", []Entry{fsdTo5(nil, engineer(t, elviraMartuuk))},
			map[gamedata.EngineerID]Standing{elviraMartuuk: {Unlocked: false, Rank: 4}}, 5},
		// The count is over every entry: two at rank 3, and grade 5 of the
		// thrusters at rank 4.
		{"two_entries", []Entry{
			fsdTo5(nil, engineer(t, felicityFarseer)),
			{Group: thrusters, Blueprint: blueprint(t, thrusters, "enginedirty"), TargetGrade: 5, Engineer: engineer(t, professorPalin)},
		}, at(map[gamedata.EngineerID]int{felicityFarseer: 3, professorPalin: 4}), 3},
		// Grade 4 is finished, so it takes no roll and is no grade step:
		// only grade 5 is counted.
		{"a_grade_with_no_roll_left_is_not_counted", []Entry{fsdTo5(&Fitted{
			Slot: "FrameShiftDrive", BlueprintKey: "fsdlongrange", Grade: 4, Progress: 1, EffectKnown: true, Known: true,
		}, nil)}, at(map[gamedata.EngineerID]int{felicityFarseer: 3}), 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := mustPlan(t, c.entries, c.standings, nil)
			if r.GradesAboveRank != c.want {
				t.Errorf("GradesAboveRank = %d; want %d", r.GradesAboveRank, c.want)
			}
			if marked := countRise(r); marked != r.GradesAboveRank {
				t.Errorf("GradesAboveRank = %d; the grades marked rank_must_rise_first are %d", r.GradesAboveRank, marked)
			}
		})
	}
	t.Run("needs_gives_the_same_count", func(t *testing.T) {
		for _, c := range cases {
			r := mustPlan(t, c.entries, c.standings, nil)
			_, above, err := Needs(c.entries, c.standings)
			if err != nil {
				t.Fatalf("%s: Needs: %v", c.name, err)
			}
			if above != r.GradesAboveRank {
				t.Errorf("%s: Needs counts %d; Plan counts %d", c.name, above, r.GradesAboveRank)
			}
		}
	})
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
		needs, _, err := Needs(entries, everyoneAt5())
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
			t.Errorf("rolls = %v; want each grade at its lowest rank", got)
		}
		for _, g := range e.Grades {
			if !g.RankMustRiseFirst {
				t.Errorf("grade %d: rank must rise = false; want true", g.Grade)
			}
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
	for name, entries := range plans {
		t.Run(name, func(t *testing.T) {
			r := mustPlan(t, entries, everyoneAt5(), map[string]int{"iron": 3})
			fromPlan := map[string]int{}
			for _, m := range r.Materials {
				fromPlan[m.Material.Symbol] = m.Need
			}
			needs, above, err := Needs(entries, everyoneAt5())
			if err != nil {
				t.Fatal(err)
			}
			if above != r.GradesAboveRank {
				t.Errorf("Needs counts %d grades above the rank; Plan counts %d", above, r.GradesAboveRank)
			}
			if !reflect.DeepEqual(needs, fromPlan) {
				t.Errorf("Needs = %v; Plan's needs = %v", needs, fromPlan)
			}
			if len(needs) == 0 {
				t.Error("the plan needs nothing; the comparison looks at nothing")
			}
		})
	}
	t.Run("same_error", func(t *testing.T) {
		bad := []Entry{{Group: cellBank, Blueprint: blueprint(t, cellBank, "shieldcellbankrapid"), TargetGrade: 5}}
		_, planErr := Plan(bad, nil, nil)
		needs, above, needsErr := Needs(bad, nil)
		if planErr == nil || needsErr == nil || planErr.Error() != needsErr.Error() || needs != nil || above != 0 {
			t.Errorf("Plan err %v, Needs err %v, %v and %d; want the same error, no needs and no count", planErr, needsErr, needs, above)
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
	if _, _, err := Needs(entries, standings); err != nil {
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
