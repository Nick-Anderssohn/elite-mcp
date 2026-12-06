package livecheck

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// TestReplayRecipesLogic checks the recipe replay on folders built by hand.
// Each folder is a login and the rolls of a test. A roll that spends its
// recipe matches; in each other folder one material is planted wrong, in
// each way a spend can disagree, and must be reported; and only a roll with
// no agreed recipe is set aside, never counted as a match.
//
// The recipes come from the tables, so that the test shows the comparison,
// whatever a row holds. Their materials are written as the game may write
// them, in other capitals or wrapped, which the replay must read as the
// table's symbols.
func TestReplayRecipesLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	blueprint, ok := gamedata.BlueprintByJournal(journaltest.FSDLongRangeGrade5, "")
	if !ok {
		t.Fatal("the blueprints table does not find FSD_LongRange by its grade 5 id")
	}
	grade5, ok := blueprint.Recipe(5)
	if !ok || len(grade5.Ingredients) < 2 {
		t.Fatalf("FSD_LongRange grade 5 has no recipe of two materials or more: %+v", grade5)
	}
	effect, ok := gamedata.EffectBySymbol("special_fsd_heavy")
	if !ok || len(effect.Ingredients) < 2 {
		t.Fatalf("Mass Manager has no recipe of two materials or more: %+v", effect)
	}
	// written returns a recipe as a roll's line writes it: the first
	// material in capitals, the second wrapped.
	written := func(in []gamedata.Ingredient) []journaltest.Material {
		out := make([]journaltest.Material, len(in))
		for i, m := range in {
			name := m.Material
			switch i {
			case 0:
				name = strings.ToUpper(name)
			case 1:
				name = "$" + name + "_name;"
			}
			out[i] = journaltest.Material{Name: name, Count: m.Count}
		}
		return out
	}

	// blueprintRoll is a roll of FSD_LongRange at grade 5 that spends what
	// is given; effectRoll applies Mass Manager and spends what is given.
	blueprintRoll := func(n int, spent []journaltest.Material) string {
		return journaltest.EngineerCraft{At: sec(n), Ingredients: spent,
			Engineering: journaltest.Engineering{BlueprintID: journaltest.FSDLongRangeGrade5, Level: 5, Quality: 0.2}}.Line()
	}
	effectRoll := func(n int, spent []journaltest.Material) string {
		return journaltest.EngineerCraft{At: sec(n), Ingredients: spent, ApplyExperimentalEffect: "special_fsd_heavy",
			Engineering: journaltest.Engineering{BlueprintID: journaltest.FSDLongRangeGrade5, Level: 5, Quality: 0.2,
				ExperimentalEffect: "special_fsd_heavy", ExperimentalEffectLocalised: "Mass Manager"}}.Line()
	}
	// changed returns the blueprint's recipe, as written, after change.
	changed := func(change func(spent []journaltest.Material) []journaltest.Material) []journaltest.Material {
		return change(written(grade5.Ingredients))
	}
	folder := func(rolls ...string) []string {
		return append([]string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at}.Line(),
			journaltest.LoadGame{At: at}.Line(),
		}, rolls...)
	}

	// A grade with no agreed recipe: Scoop Rate Enhanced, a blueprint of
	// 2026, at grade 5, by its id, the journal's name for it being not
	// known; and an effect with no agreed recipe.
	const scoopRateGrade5 = 129041437
	scoop, ok := gamedata.BlueprintByJournal(scoopRateGrade5, "")
	if _, agreed := scoop.Recipe(5); !ok || agreed {
		t.Fatalf("the blueprints table finds id %d: %v, with a recipe at grade 5: %v; want found, with none", scoopRateGrade5, ok, agreed)
	}
	if e, ok := gamedata.EffectBySymbol("special_choke_canister"); !ok || len(e.Ingredients) != 0 {
		t.Fatalf("special_choke_canister: found %v with %d ingredients, want found with none", ok, len(e.Ingredients))
	}
	noRecipe := []string{
		journaltest.EngineerCraft{At: sec(3), Slot: "Slot04_Size3", Module: "int_fuelscoop_size3_class5",
			Engineering: journaltest.Engineering{BlueprintID: scoopRateGrade5, Level: 5, Quality: 0.2},
			Omit:        []string{"BlueprintName", "Modifiers"}}.Line(),
		journaltest.EngineerCraft{At: sec(4), Slot: "SmallHardpoint1", Module: "hpt_minelauncher_fixed_small",
			ApplyExperimentalEffect: "special_choke_canister",
			Engineering: journaltest.Engineering{BlueprintName: "Weapon_HighCapacity", Level: 1, Quality: 1,
				ExperimentalEffect: "special_choke_canister", ExperimentalEffectLocalised: "Ion Disruption"},
			Omit: []string{"Modifiers"}}.Line(),
	}

	cases := []struct {
		name  string
		lines []string
		want  recipesReplayCount
	}{
		{
			name:  "matching_blueprint_roll",
			lines: folder(blueprintRoll(1, written(grade5.Ingredients))),
			want:  recipesReplayCount{Cases: 1, Matched: 1, BlueprintRolls: 1},
		},
		{
			name:  "matching_effect_roll",
			lines: folder(effectRoll(1, written(effect.Ingredients))),
			want:  recipesReplayCount{Cases: 1, Matched: 1, EffectRolls: 1},
		},
		{
			// One material of the recipe spent in another's place: the one
			// spent is not in the recipe, and the one in the recipe was not
			// spent.
			name: "wrong_material",
			lines: folder(blueprintRoll(1, changed(func(s []journaltest.Material) []journaltest.Material {
				s[0].Name = "iron"
				return s
			}))),
			want: recipesReplayCount{Cases: 1, BlueprintRolls: 1, WrongMaterial: 2},
		},
		{
			// A material of the recipe left out of the spend.
			name:  "missing_material",
			lines: folder(blueprintRoll(1, written(grade5.Ingredients)[1:])),
			want:  recipesReplayCount{Cases: 1, BlueprintRolls: 1, WrongMaterial: 1},
		},
		{
			name: "wrong_count",
			lines: folder(effectRoll(1, func() []journaltest.Material {
				s := written(effect.Ingredients)
				s[1].Count++
				return s
			}())),
			want: recipesReplayCount{Cases: 1, EffectRolls: 1, WrongCount: 1},
		},
		{
			// Beside a roll that matches, a roll of each kind with no agreed
			// recipe: each is set aside and none is a match.
			name:  "no_agreed_recipe_is_set_aside",
			lines: folder(append([]string{blueprintRoll(1, written(grade5.Ingredients))}, noRecipe...)...),
			want:  recipesReplayCount{Cases: 1, Matched: 1, SetAside: 2, BlueprintRolls: 2, EffectRolls: 1},
		},
		{
			// A grade above the blueprint's own top grade is in no table:
			// it is reported, and not set aside.
			name: "grade_not_in_table",
			lines: folder(journaltest.EngineerCraft{At: sec(1), Ingredients: written(grade5.Ingredients),
				Engineering: journaltest.Engineering{Level: blueprint.TopGrade + 1, Quality: 0.2}}.Line()),
			want: recipesReplayCount{Cases: 1, BlueprintRolls: 1, NotInTable: 1},
		},
		{
			// A folder with no roll counts nothing: the live test then fails
			// for want of a case.
			name:  "no_roll",
			lines: folder(),
			want:  recipesReplayCount{},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			got, err := replayRecipesFolder(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("replayRecipesFolder = %+v, want %+v", got, tc.want)
			}
		})
	}

	t.Run("line", func(t *testing.T) {
		c := recipesReplayCount{Cases: 147, Matched: 147, BlueprintRolls: 132, EffectRolls: 15}
		if got, want := c.String(), "replay recipes: cases=147 matched=147 set_aside=0 blueprint_rolls=132 effect_rolls=15"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}
