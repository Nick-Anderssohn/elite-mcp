package statetools

import (
	"errors"
	"slices"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/engineering"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The ship of these tests. Module codes, blueprint names, blueprint ids and
// effect codes are the game's own; every grade and progress is made up.

// fsdLongRangeG3 is the game's blueprint id of FSD_LongRange at grade 3.
const fsdLongRangeG3 gamedata.BlueprintID = 128673692

// inTable returns a module in its slot, as a view gives it, and fails the
// test when no table holds its code.
func inTable(t *testing.T, slot, code string, e commander.FittedEngineering) commander.Fitted {
	t.Helper()
	f := module(slot, code)
	if !f.InTable {
		t.Fatalf("no table holds %s", code)
	}
	f.Engineering = e
	return f
}

// notEngineered is the engineering of a module known to have none.
func notEngineered() commander.FittedEngineering {
	return commander.FittedEngineering{Known: commander.KnownYes, EffectKnown: commander.KnownYes, ValuesKnown: commander.KnownYes}
}

// planShip returns a known loadout: a drive with FSD_LongRange at grade 3
// and a third done, with the Mass Manager effect; thrusters and a power plant
// with no engineering; two pulse lasers; a shield booster bought since the
// last loadout line, whose engineering is not known; a module no table
// holds; and a paint job.
func planShip(t *testing.T) commander.Loadout {
	t.Helper()
	drive := notEngineered()
	drive.BlueprintID = commander.Some(fsdLongRangeG3)
	drive.Blueprint = commander.Some("FSD_LongRange")
	drive.Grade, drive.Progress = commander.Some(3), commander.Some(0.333333)
	drive.Effect = commander.Some("special_fsd_heavy")
	return commander.Loadout{Known: commander.KnownYes, ShipID: 1, Modules: []commander.Fitted{
		inTable(t, "FrameShiftDrive", "int_hyperdrive_size5_class5", drive),
		inTable(t, "MainEngines", "int_engine_size4_class5", notEngineered()),
		inTable(t, "PowerPlant", "int_powerplant_size5_class2", notEngineered()),
		inTable(t, "MediumHardpoint1", "hpt_pulselaser_gimbal_medium", notEngineered()),
		inTable(t, "SmallHardpoint1", "hpt_pulselaser_fixed_small", notEngineered()),
		inTable(t, "TinyHardpoint1", "hpt_shieldbooster_size0_class5",
			commander.FittedEngineering{Known: commander.NotKnownSinceAChange}),
		module("Slot01_Size6", "int_madeup_size6_class5"),
		module("PaintJob", "paintjob_sidewinder_default"),
	}}
}

// resolveOne resolves one typed entry against the test's ship, and fails
// the test on an error.
func resolveOne(t *testing.T, in planEntryInput) engineering.Entry {
	t.Helper()
	got, err := resolvePlanEntries([]planEntryInput{in}, planShip(t))
	if err != nil {
		t.Fatalf("resolvePlanEntries(%+v): %v", in, err)
	}
	if len(got) != 1 {
		t.Fatalf("resolved %d entries, want 1", len(got))
	}
	return got[0]
}

// entryErr resolves typed entries against the test's ship, and returns the
// error, which must be about the entry at place entry and the property
// field, and must wrap an error of type E.
func entryErr[E error](t *testing.T, entry int, field planField, typed ...planEntryInput) E {
	t.Helper()
	got, err := resolvePlanEntries(typed, planShip(t))
	if err == nil {
		t.Fatalf("resolvePlanEntries(%+v) = %+v, want an error", typed, got)
	}
	var pe *planEntryError
	if !errors.As(err, &pe) {
		t.Fatalf("err = %v, want a *planEntryError", err)
	}
	if pe.Entry != entry || pe.Field != field {
		t.Errorf("error about entry %d, %s; want entry %d, %s", pe.Entry, pe.Field, entry, field)
	}
	var want E
	if !errors.As(err, &want) {
		t.Fatalf("err = %v (%T), want a %T", err, pe.Err, want)
	}
	return want
}

// names returns the names of blueprints or effects.
func names[T any](rows []T, name func(T) string) []string {
	var out []string
	for _, r := range rows {
		out = append(out, name(r))
	}
	return out
}

func nameOfBlueprint(b gamedata.Blueprint) string { return b.Name }
func nameOfEffect(e gamedata.Effect) string       { return e.Name }

// TestResolvePlanEntries checks that typed entries are turned into the
// entries engineering plans: a fitted module found by its slot, its name or
// its kind, with its engineering copied out; a kind of module; the blueprint,
// effect and engineer looked up; and each error, with the entry, the property
// and the names to choose from.
func TestResolvePlanEntries(t *testing.T) {
	increasedRange := planEntryInput{Blueprint: "Increased Range", TargetGrade: 5, FittedModule: "FrameShiftDrive"}

	t.Run("fitted_by_slot", func(t *testing.T) {
		in := increasedRange
		in.ExperimentalEffect, in.Engineer, in.Label = "Mass Manager", "Felicity Farseer", "jump"
		e := resolveOne(t, in)
		if e.Label != "jump" || e.Group != "frame_shift_drive" || e.TargetGrade != 5 {
			t.Errorf("entry = %+v, want the label, the drive's group and the grade as typed", e)
		}
		if e.Blueprint.Key != "fsdlongrange" || e.Blueprint.Name != "Increased FSD Range" {
			t.Errorf("blueprint = %q %q, want Increased FSD Range", e.Blueprint.Key, e.Blueprint.Name)
		}
		if e.Effect == nil || e.Effect.Symbol != "special_fsd_heavy" {
			t.Errorf("effect = %+v, want Mass Manager", e.Effect)
		}
		if e.Engineer == nil || e.Engineer.ID != 300100 {
			t.Errorf("engineer = %+v, want Felicity Farseer", e.Engineer)
		}
		want := engineering.Fitted{Slot: "FrameShiftDrive", BlueprintKey: "fsdlongrange", Grade: 3, Progress: 0.333333,
			EffectSymbol: "special_fsd_heavy", EffectKnown: true, Known: true}
		if e.Fitted == nil || *e.Fitted != want {
			t.Errorf("fitted = %+v, want %+v", e.Fitted, want)
		}
		// The planner takes the entry as resolved: it starts from the drive's
		// grade, and its effect is already applied.
		r, err := engineering.Plan([]engineering.Entry{e}, nil, nil)
		if err != nil {
			t.Fatalf("Plan: %v", err)
		}
		if got := r.Entries[0]; got.Start.From != engineering.FromLoadout || got.Start.Grade != 3 || got.Effect == nil || !got.Effect.AlreadyApplied {
			t.Errorf("planned %+v, want a start from the loadout at grade 3 with the effect applied", got)
		}
	})

	t.Run("fitted_by_name", func(t *testing.T) {
		e := resolveOne(t, planEntryInput{Blueprint: "Overcharged", TargetGrade: 5, FittedModule: "power plant"})
		if e.Group != "power_plant" || e.Blueprint.Name != "Overcharged Power Plant" {
			t.Errorf("entry = %+v, want Overcharged Power Plant on the power plant", e)
		}
		want := engineering.Fitted{Slot: "PowerPlant", EffectKnown: true, Known: true}
		if e.Fitted == nil || *e.Fitted != want {
			t.Errorf("fitted = %+v, want a module with no engineering, %+v", e.Fitted, want)
		}
		if e.Effect != nil || e.Engineer != nil {
			t.Errorf("effect %+v, engineer %+v; want none: none was typed", e.Effect, e.Engineer)
		}
	})

	t.Run("fitted_by_kind", func(t *testing.T) {
		// The supercruise overcharge drive's name is not "Frame Shift
		// Drive": the word finds it by its kind.
		l := planShip(t)
		l.Modules[0] = inTable(t, "FrameShiftDrive", "int_hyperdrive_overcharge_size5_class5", notEngineered())
		in := increasedRange
		in.FittedModule = "frame shift drive"
		got, err := resolvePlanEntries([]planEntryInput{in}, l)
		if err != nil {
			t.Fatal(err)
		}
		if f, _ := findFitted(l.Modules, in.FittedModule); f.by != byKind {
			t.Fatalf("the word was taken as %d, want by kind", f.by)
		}
		if e := got[0]; e.Group != "frame_shift_drive" || e.Fitted == nil || e.Fitted.Slot != "FrameShiftDrive" || e.Fitted.BlueprintKey != "" {
			t.Errorf("entry = %+v, fitted %+v; want the drive with no engineering", e, e.Fitted)
		}
	})

	t.Run("two_fitted_modules_match", func(t *testing.T) {
		err := entryErr[*severalFittedError](t, 0, fieldFittedModule,
			planEntryInput{Blueprint: "Efficient", TargetGrade: 3, FittedModule: "pulse laser"})
		if !slices.Equal(err.Slots, []string{"MediumHardpoint1", "SmallHardpoint1"}) || err.Word != "pulse laser" {
			t.Errorf("error = %+v, want both lasers' slots", err)
		}
	})

	t.Run("a_kind_of_module", func(t *testing.T) {
		e := resolveOne(t, planEntryInput{Blueprint: "Dirty Drive Tuning", TargetGrade: 5, ModuleKind: "thrusters",
			ExperimentalEffect: "Drag Drives"})
		if e.Group != "thrusters" || e.Fitted != nil {
			t.Errorf("entry = %+v, want the thrusters' group and no fitted module", e)
		}
		if e.Blueprint.Name != "Dirty Drive Tuning" || e.Effect == nil || e.Effect.Name != "Drag Drives" {
			t.Errorf("blueprint %q, effect %+v; want Dirty Drive Tuning with Drag Drives", e.Blueprint.Name, e.Effect)
		}
		// A kind of module needs no loadout.
		if _, err := resolvePlanEntries([]planEntryInput{{Blueprint: "Dirty Drive Tuning", TargetGrade: 5, ModuleKind: "thrusters"}},
			commander.Loadout{Known: commander.NotInJournals}); err != nil {
			t.Errorf("a kind of module with no loadout known: %v", err)
		}
		// An unknown kind gets the closest names.
		err := entryErr[*unknownNameError](t, 0, fieldModuleKind,
			planEntryInput{Blueprint: "Dirty Drive Tuning", TargetGrade: 5, ModuleKind: "thrusterz"})
		if !slices.Contains(err.Choices, "Thrusters") || err.Group != "" {
			t.Errorf("error = %+v, want Thrusters among the closest names", err)
		}
	})

	t.Run("neither_given", func(t *testing.T) {
		err := entryErr[*moduleChoiceError](t, 1, fieldFittedModule,
			increasedRange, planEntryInput{Blueprint: "Overcharged", TargetGrade: 5, FittedModule: "  "})
		if err.Both {
			t.Error("Both is true for neither given")
		}
	})

	t.Run("both_given", func(t *testing.T) {
		in := increasedRange
		in.ModuleKind = "frame shift drive"
		if err := entryErr[*moduleChoiceError](t, 0, fieldFittedModule, in); !err.Both {
			t.Error("Both is false for both given")
		}
	})

	t.Run("unknown_blueprint", func(t *testing.T) {
		in := increasedRange
		in.Blueprint = "Made Up Blueprint"
		err := entryErr[*unknownNameError](t, 0, fieldBlueprint, in)
		want := names(gamedata.BlueprintsFor("frame_shift_drive"), nameOfBlueprint)
		if err.Word != in.Blueprint || err.Group != "frame_shift_drive" || len(want) == 0 || !slices.Equal(err.Choices, want) {
			t.Errorf("error = %+v, want every blueprint of the frame shift drive: %q", err, want)
		}
	})

	t.Run("blueprint_of_another_group", func(t *testing.T) {
		in := increasedRange
		in.Blueprint = "Dirty Drive Tuning"
		if _, ok, _ := gamedata.FindBlueprint("thrusters", in.Blueprint); !ok {
			t.Fatal("the thrusters do not take Dirty Drive Tuning")
		}
		err := entryErr[*unknownNameError](t, 0, fieldBlueprint, in)
		want := names(gamedata.BlueprintsFor("frame_shift_drive"), nameOfBlueprint)
		if err.Group != "frame_shift_drive" || !slices.Equal(err.Choices, want) {
			t.Errorf("error = %+v, want every blueprint of the frame shift drive: %q", err, want)
		}
	})

	t.Run("unknown_effect", func(t *testing.T) {
		in := increasedRange
		in.ExperimentalEffect = "Made Up Effect"
		err := entryErr[*unknownNameError](t, 0, fieldEffect, in)
		want := names(gamedata.EffectsFor("frame_shift_drive"), nameOfEffect)
		if err.Word != in.ExperimentalEffect || err.Group != "frame_shift_drive" || len(want) == 0 || !slices.Equal(err.Choices, want) {
			t.Errorf("error = %+v, want every effect of the frame shift drive: %q", err, want)
		}
	})

	t.Run("effect_of_another_group", func(t *testing.T) {
		in := increasedRange
		in.ExperimentalEffect = "Drag Drives"
		if _, ok, _ := gamedata.FindEffect("thrusters", in.ExperimentalEffect); !ok {
			t.Fatal("the thrusters do not take Drag Drives")
		}
		err := entryErr[*unknownNameError](t, 0, fieldEffect, in)
		want := names(gamedata.EffectsFor("frame_shift_drive"), nameOfEffect)
		if err.Group != "frame_shift_drive" || !slices.Equal(err.Choices, want) {
			t.Errorf("error = %+v, want every effect of the frame shift drive: %q", err, want)
		}
	})

	t.Run("unknown_engineer", func(t *testing.T) {
		in := increasedRange
		in.Engineer = "Felicity Farsear"
		err := entryErr[*unknownNameError](t, 0, fieldEngineer, in)
		if err.Word != in.Engineer || err.Group != "" || !slices.Contains(err.Choices, "Felicity Farseer") {
			t.Errorf("error = %+v, want Felicity Farseer among the closest names", err)
		}
	})

	t.Run("on_foot_engineer", func(t *testing.T) {
		in := increasedRange
		in.Engineer = "Domino Green"
		err := entryErr[*onFootEngineerError](t, 0, fieldEngineer, in)
		if !err.Engineer.OnFoot || err.Engineer.Name != "Domino Green" {
			t.Errorf("error = %+v, want Domino Green, who works on suits", err)
		}
	})

	t.Run("loadout_not_known", func(t *testing.T) {
		_, err := resolvePlanEntries([]planEntryInput{increasedRange}, commander.Loadout{Known: commander.NotWrittenYet})
		var nk *loadoutNotKnownError
		var pe *planEntryError
		if !errors.As(err, &nk) || nk.Known != commander.NotWrittenYet || !errors.As(err, &pe) || pe.Field != fieldFittedModule {
			t.Errorf("err = %v, want a *loadoutNotKnownError saying why, about fitted_module", err)
		}
	})

	t.Run("fitted_module_not_found", func(t *testing.T) {
		in := increasedRange
		in.FittedModule = "fuel scoop"
		if err := entryErr[*notFittedError](t, 0, fieldFittedModule, in); err.word != "fuel scoop" {
			t.Errorf("error = %+v, want the word typed", err)
		}
		in.FittedModule = "PaintJob"
		entryErr[*noSuchModuleError](t, 0, fieldFittedModule, in)
	})

	t.Run("fitted_module_in_no_table", func(t *testing.T) {
		in := increasedRange
		in.FittedModule = "Slot01_Size6"
		if err := entryErr[*fittedNotInTableError](t, 0, fieldFittedModule, in); err.Slot != "Slot01_Size6" {
			t.Errorf("error = %+v, want the module's slot", err)
		}
	})

	t.Run("engineering_not_known", func(t *testing.T) {
		e := resolveOne(t, planEntryInput{Blueprint: "Resistance Augmented", TargetGrade: 5, FittedModule: "shield booster"})
		if want := (engineering.Fitted{Slot: "TinyHardpoint1"}); e.Fitted == nil || *e.Fitted != want {
			t.Errorf("fitted = %+v, want %+v: nothing of its engineering known", e.Fitted, want)
		}
	})

	t.Run("effect_not_known", func(t *testing.T) {
		l := planShip(t)
		l.Modules[0].Engineering.EffectKnown = commander.NotKnownSinceAChange
		l.Modules[0].Engineering.Effect = commander.Opt[string]{}
		got, err := resolvePlanEntries([]planEntryInput{increasedRange}, l)
		if err != nil {
			t.Fatal(err)
		}
		f := got[0].Fitted
		if f == nil || f.EffectKnown || f.EffectSymbol != "" || f.BlueprintKey != "fsdlongrange" || f.Grade != 3 {
			t.Errorf("fitted = %+v, want the blueprint and grade known and the effect not", f)
		}
	})

	t.Run("blueprint_in_place_in_no_table", func(t *testing.T) {
		l := planShip(t)
		l.Modules[0].Engineering.BlueprintID = commander.Opt[gamedata.BlueprintID]{}
		l.Modules[0].Engineering.Blueprint = commander.Some("Made_Up_Blueprint")
		got, err := resolvePlanEntries([]planEntryInput{increasedRange}, l)
		if err != nil {
			t.Fatal(err)
		}
		if f := got[0].Fitted; f == nil || f.BlueprintKey == "" || f.BlueprintKey == got[0].Blueprint.Key {
			t.Errorf("fitted = %+v, want another blueprint, kept by the journal's name", f)
		}
	})

	t.Run("several_entries_in_order", func(t *testing.T) {
		typed := []planEntryInput{
			{Blueprint: "Dirty Drive Tuning", TargetGrade: 5, FittedModule: "thrusters", ExperimentalEffect: "Drag Drives"},
			{Blueprint: "Overcharged", TargetGrade: 5, FittedModule: "power plant"},
		}
		got, err := resolvePlanEntries(typed, planShip(t))
		if err != nil {
			t.Fatal(err)
		}
		if len(got) != 2 || got[0].Group != "thrusters" || got[1].Group != "power_plant" {
			t.Errorf("entries = %+v, want the thrusters then the power plant", got)
		}
		// The error is about the first entry that cannot be resolved.
		typed = append(typed, planEntryInput{Blueprint: "Made Up", TargetGrade: 1, ModuleKind: "thrusters"},
			planEntryInput{Blueprint: "Overcharged", TargetGrade: 5})
		entryErr[*unknownNameError](t, 2, fieldBlueprint, typed...)
	})
}
