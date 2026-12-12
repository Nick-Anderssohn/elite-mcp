package statetools

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// planView is what a plan starts from in these tests: the ship planShip
// gives, no material held, and Felicity Farseer unlocked at rank 5.
func planView(t *testing.T) commander.EngineeringInputsView {
	t.Helper()
	felicity, _ := gamedata.EngineerByID(300100)
	return commander.EngineeringInputsView{
		Loadout:   planShip(t),
		Materials: commander.Materials{Known: commander.KnownYes},
		Engineers: commander.Engineers{Known: commander.KnownYes, Named: []commander.EngineerStanding{{
			ID: felicity.ID, Engineer: felicity, InTable: true,
			Stage: commander.Some(commander.StageUnlocked), Rank: commander.Some(5),
		}}},
	}
}

// fsdEntry is an entry on the drive of planShip, to grade 5.
func fsdEntry() planEntryInput {
	return planEntryInput{Blueprint: "Increased Range", TargetGrade: 5, FittedModule: "frame shift drive"}
}

// planErrorOf returns the text of the error the tool answers typed with,
// failing the test when it answers with a plan or with an error not written
// for the model.
func planErrorOf(t *testing.T, typed ...planEntryInput) string {
	t.Helper()
	in := engineeringPlanInput{Entries: typed}
	err := checkPlanInput(in)
	if err == nil {
		var out engineeringPlanOutput
		out, err = planOutput(planView(t), in)
		if err == nil {
			t.Fatalf("the tool answered with a plan: %+v", out)
		}
	}
	return userText(t, err)
}

// userText returns the text of an error written for the model, failing the
// test for any other.
func userText(t *testing.T, err error) string {
	t.Helper()
	if err == nil || err.Error() == toolkit.GenericFailure || err.Error() == "" {
		t.Fatalf("err = %v, want an error written for the model", err)
	}
	return err.Error()
}

// says fails the test unless text holds every one of wants.
func says(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, w := range wants {
		if !strings.Contains(text, w) {
			t.Errorf("the text does not say %q: %s", w, text)
		}
	}
}

// TestEngineeringPlanErrorWording checks the text of each kind of error the
// tool answers with: each names the entry, by its place and its label, says
// what is wrong and what to do, and gives the names to choose from.
func TestEngineeringPlanErrorWording(t *testing.T) {
	second := func(in planEntryInput) []planEntryInput { return []planEntryInput{fsdEntry(), in} }

	t.Run("no_entry", func(t *testing.T) {
		says(t, planErrorOf(t), "no entry", "at least one")
	})
	t.Run("label_too_long", func(t *testing.T) {
		in := fsdEntry()
		in.Label = strings.Repeat("é", maxPlanLabelChars+1)
		says(t, planErrorOf(t, second(in)...), "Entry 2", "41 characters", "at most 40")
		in.Label = strings.Repeat("é", maxPlanLabelChars)
		if err := checkPlanInput(engineeringPlanInput{Entries: []planEntryInput{in}}); err != nil {
			t.Errorf("a label of %d characters is refused: %v", maxPlanLabelChars, err)
		}
	})
	t.Run("both_given", func(t *testing.T) {
		in := fsdEntry()
		in.ModuleKind, in.Label = "thrusters", "Drive"
		says(t, planErrorOf(t, second(in)...), `Entry 2 ("Drive") gives both fitted_module and module_kind`, "not both")
	})
	t.Run("neither_given", func(t *testing.T) {
		in := fsdEntry()
		in.FittedModule = ""
		says(t, planErrorOf(t, in), "Entry 1 gives neither fitted_module nor module_kind")
	})
	t.Run("no_such_module", func(t *testing.T) {
		in := fsdEntry()
		in.FittedModule = "frame shift drivv"
		says(t, planErrorOf(t, in), "Entry 1", `named "frame shift drivv"`, "Frame Shift Drive", "fitted_module", "ship_loadout")
	})
	t.Run("not_fitted", func(t *testing.T) {
		in := fsdEntry()
		in.FittedModule = "shield generator"
		says(t, planErrorOf(t, in), "Entry 1", `no module fitted to the ship the plan is for is "shield generator"`, "with the plan's ship_id if it has one", "module_kind")
	})
	t.Run("several_fitted", func(t *testing.T) {
		in := planEntryInput{Blueprint: "Efficient", TargetGrade: 5, FittedModule: "pulse laser"}
		says(t, planErrorOf(t, in), "Entry 1", "more than one fitted module", "MediumHardpoint1, SmallHardpoint1")
	})
	t.Run("fitted_not_in_table", func(t *testing.T) {
		in := planEntryInput{Blueprint: "Efficient", TargetGrade: 5, FittedModule: "Slot01_Size6"}
		says(t, planErrorOf(t, in), "Entry 1", "slot Slot01_Size6", "tables do not know", "module_kind")
	})
	t.Run("unknown_kind_of_module", func(t *testing.T) {
		in := planEntryInput{Blueprint: "Dirty Drive Tuning", TargetGrade: 5, ModuleKind: "thrusterz"}
		says(t, planErrorOf(t, in), "Entry 1", `no kind of module is named "thrusterz"`, `"Thrusters"`, "module_kind")
	})
	t.Run("unknown_blueprint", func(t *testing.T) {
		in := fsdEntry()
		in.Blueprint = "Faster Shields"
		text := planErrorOf(t, in)
		says(t, text, "Entry 1", "no single blueprint of the Frame Shift Drive", `"Faster Shields"`, `"Increased FSD Range"`, "in blueprint")
		for _, b := range gamedata.BlueprintsFor(gamedata.ModuleGroup("frame_shift_drive")) {
			says(t, text, `"`+b.Name+`"`)
		}
	})
	t.Run("unknown_experimental_effect", func(t *testing.T) {
		in := fsdEntry()
		in.ExperimentalEffect = "Drag Drives"
		says(t, planErrorOf(t, in), "Entry 1", "no single experimental effect of the Frame Shift Drive", `"Mass Manager"`, "in experimental_effect")
	})
	t.Run("unknown_engineer", func(t *testing.T) {
		in := fsdEntry()
		in.Engineer = "Felicity Farsear"
		says(t, planErrorOf(t, in), "Entry 1", `no engineer is named "Felicity Farsear"`, `"Felicity Farseer"`, "in engineer")
	})
	t.Run("on_foot_engineer", func(t *testing.T) {
		in := fsdEntry()
		in.Engineer = "Jude Navarro"
		says(t, planErrorOf(t, in), "Entry 1", "Jude Navarro works on suits and hand weapons", "leave engineer out")
	})
	t.Run("target_above_top_grade", func(t *testing.T) {
		in := planEntryInput{Blueprint: "Rapid Charge", TargetGrade: 5, ModuleKind: "shield cell bank"}
		says(t, planErrorOf(t, in), "Entry 1", "has grades up to 4", "cannot be 5", "target_grade 4 or less")
	})
	t.Run("engineer_does_not_offer_the_grade", func(t *testing.T) {
		in := planEntryInput{Blueprint: "Dirty Drive Tuning", TargetGrade: 5, ModuleKind: "thrusters", Engineer: "Felicity Farseer"}
		says(t, planErrorOf(t, in), "Entry 1", "Felicity Farseer offers the Thrusters up to grade 3, not 5", "Professor Palin", "leave engineer out")
	})
	t.Run("engineer_does_not_work_on_the_module", func(t *testing.T) {
		in := fsdEntry()
		in.Engineer = "Hera Tani"
		says(t, planErrorOf(t, in), "Entry 1", "Hera Tani does not work on the Frame Shift Drive", "Felicity Farseer")
	})
	t.Run("no_engineer_works_on_it", func(t *testing.T) {
		in := planEntryInput{Blueprint: "Anti-Guardian Zone Resistance", TargetGrade: 1, ModuleKind: "guardian gauss cannon"}
		says(t, planErrorOf(t, in), "Entry 1", "no engineer works on the Guardian Gauss Cannon")
	})
	t.Run("no_engineer_offers_the_grade", func(t *testing.T) {
		says(t, userText(t, planErrorText(&engineering.NoEngineerOffersError{Entry: 1, Group: "thrusters", TargetGrade: 5, HighestOffered: 3}, nil)),
			"Entry 2: no engineer offers the Thrusters to grade 5", "the highest any offers is 3", "target_grade 3 or less")
	})
	t.Run("plan_size", func(t *testing.T) {
		says(t, userText(t, planErrorText(&engineering.PlanSizeError{Entries: 12, Max: engineering.MaxPlanEntries}, nil)), fmt.Sprintf("1 to %d", engineering.MaxPlanEntries), "12 entries")
	})
	t.Run("invalid_entry", func(t *testing.T) {
		typed := []planEntryInput{{Label: "Guns"}}
		says(t, userText(t, planErrorText(&engineering.InvalidEntryError{Field: engineering.FieldTargetGrade, Problem: engineering.ProblemGradeOutOfRange, Value: "7"}, typed)),
			`Entry 1 ("Guns")`, "target_grade is 7", "1 to 5")
		says(t, userText(t, planErrorText(&engineering.InvalidEntryError{Field: engineering.FieldBlueprint, Problem: engineering.ProblemNotForGroup, Value: "fsdlongrange", Choices: []string{"Dirty Drive Tuning"}}, typed)),
			"does not fit the module", `"Dirty Drive Tuning"`)
		says(t, userText(t, planErrorText(&engineering.InvalidEntryError{Field: engineering.FieldGroup, Problem: engineering.ProblemUnknownGroup, Value: "nothing"}, typed)),
			"not one the server knows")
	})
	t.Run("other_error_is_generic", func(t *testing.T) {
		other := errors.New("something else")
		if err := planErrorText(other, nil); err != other {
			t.Errorf("planErrorText(%v) = %v, want it unchanged, for toolkit to log", other, err)
		}
	})
}

// TestPlanWarningsWordEachRowInDoubt checks the warning of each kind of row
// in doubt a plan can use: each names the row, says which table marks it and
// gives the table's reason; and a row whose key cannot be read back, or of a
// kind not worded, gets the plain sentence. The rows of a blueprint, an
// effect, an engineer and an engineer's offer come from engineering.Plan, so
// a change to how engineering keys them is caught here; no engineer works on
// the only module whose recipes use a material in doubt, so that row is built
// as engineering builds it.
func TestPlanWarningsWordEachRowInDoubt(t *testing.T) {
	type found struct {
		doubt engineering.Doubt
		entry engineering.Entry
	}
	rows := map[engineering.DoubtKind]found{}
	planned := []engineering.DoubtKind{engineering.DoubtBlueprint, engineering.DoubtEffect, engineering.DoubtEngineer, engineering.DoubtOffer}
	all := func() bool {
		for _, k := range planned {
			if _, ok := rows[k]; !ok {
				return false
			}
		}
		return true
	}
	for _, en := range gamedata.AllEngineers() {
		if en.OnFoot || all() {
			continue
		}
		standings := map[gamedata.EngineerID]engineering.Standing{en.ID: {Unlocked: true, Rank: engineering.MaxRank}}
		for _, o := range gamedata.OffersOf(en.ID) {
			effects := []*gamedata.Effect{nil}
			for _, x := range gamedata.EffectsFor(o.Group) {
				effects = append(effects, &x)
			}
			for _, b := range gamedata.BlueprintsFor(o.Group) {
				for _, x := range effects {
					e := engineering.Entry{Group: o.Group, Blueprint: b, TargetGrade: 1, Effect: x, Engineer: &en}
					r, err := engineering.Plan([]engineering.Entry{e}, standings, nil)
					if err != nil {
						continue
					}
					for _, d := range r.Doubts {
						if _, ok := rows[d.Kind]; !ok {
							rows[d.Kind] = found{d, e}
						}
					}
				}
			}
		}
	}
	if !all() {
		t.Fatalf("the plans found rows in doubt of the kinds %v, want %v: the test needs a row in doubt of each", rows, planned)
	}
	for _, m := range gamedata.AllMaterials() {
		if m.Unsure != "" {
			rows[engineering.DoubtMaterial] = found{doubt: engineering.Doubt{Kind: engineering.DoubtMaterial, Key: m.Symbol, Name: m.Name, Reason: m.Unsure}}
			break
		}
	}
	if _, ok := rows[engineering.DoubtMaterial]; !ok {
		t.Fatal("no material is in doubt; the test needs one that is")
	}

	var entries []engineering.Entry
	var doubts []engineering.Doubt
	for _, f := range rows {
		if f.doubt.Kind != engineering.DoubtMaterial {
			entries = append(entries, f.entry)
		}
		doubts = append(doubts, f.doubt)
	}
	warnings := planWarnings(engineering.Result{Doubts: doubts}, entries, make([]string, len(entries)))
	if len(warnings) != len(doubts) {
		t.Fatalf("warnings = %q, want one for each of %d rows", warnings, len(doubts))
	}
	offer := rows[engineering.DoubtOffer]
	material, _ := gamedata.MaterialBySymbol(rows[engineering.DoubtMaterial].doubt.Key)
	for kind, wants := range map[engineering.DoubtKind][]string{
		engineering.DoubtBlueprint: {"blueprints table marks " + rows[engineering.DoubtBlueprint].doubt.Name + " as in doubt."},
		engineering.DoubtEffect:    {"experimental effects table marks " + rows[engineering.DoubtEffect].doubt.Name + " as in doubt."},
		engineering.DoubtEngineer:  {"engineers table marks " + rows[engineering.DoubtEngineer].doubt.Name + " as in doubt."},
		engineering.DoubtOffer: {"table of who works on what marks the highest grade " + offer.doubt.Name +
			" offers on the " + moduleGroupName(offer.entry.Group) + " as in doubt."},
		engineering.DoubtMaterial: {"materials table marks " + material.Name + " (" + material.Symbol + ") as in doubt, so no cap is given"},
	} {
		t.Run(string(kind), func(t *testing.T) {
			d := rows[kind].doubt
			got := doubtText(d, entries)
			says(t, got, append(wants, d.Reason)...)
			if !slices.Contains(warnings, got) {
				t.Errorf("planWarnings does not give %q: %q", got, warnings)
			}
		})
	}

	t.Run("key_not_read_back", func(t *testing.T) {
		plain := "The server's tables mark a row this plan uses, Made-up Row, as in doubt. A made-up reason."
		for _, d := range []engineering.Doubt{
			{Kind: engineering.DoubtEngineer, Key: "not a number"},
			{Kind: engineering.DoubtOffer, Key: gamedata.OfferKey(gamedata.EngineerID(1), "no_such_group")},
			{Kind: engineering.DoubtKind("made_up_kind"), Key: "made up"},
		} {
			d.Name, d.Reason = "Made-up Row", "A made-up reason."
			if got := doubtText(d, entries); got != plain {
				t.Errorf("doubtText(%+v) = %q, want %q", d, got, plain)
			}
		}
	})
}

// TestPlanMaterialOutSaysANeedAboveTheCap checks that a material whose need
// is above its cap says so, and one with no cap says nothing of it: no plan
// the tool takes reaches a cap, so this maps engineering's row directly.
func TestPlanMaterialOutSaysANeedAboveTheCap(t *testing.T) {
	m, _ := gamedata.MaterialBySymbol("protolightalloys")
	row := planMaterialOut(engineering.MaterialNeed{Material: m, InTable: true, Need: 160, Held: 10, Shortfall: 150, Cap: 150, HasCap: true, NeedAboveCap: true, UsedBy: []int{1, 0}}, true, []string{"A", "B"})
	if row.NeedAboveCap == nil || !*row.NeedAboveCap || row.Cap == nil || *row.Cap != 150 || *row.Shortfall != 150 || strings.Join(row.UsedBy, ",") != "B,A" {
		t.Errorf("row = %+v, want the need above the cap of 150 said, used by B then A", row)
	}
	row = planMaterialOut(engineering.MaterialNeed{Material: gamedata.Material{Symbol: "madeup"}, Need: 400}, false, nil)
	if row.Cap != nil || row.NeedAboveCap != nil || row.Held != nil || row.Shortfall != nil || row.Name != "" || row.Grade != nil {
		t.Errorf("row = %+v, want no cap, no held and nothing of a table", row)
	}
}
