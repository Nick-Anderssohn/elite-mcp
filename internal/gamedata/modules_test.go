package gamedata

import (
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// TestModuleByCode checks the module table and the rules on codes of each
// shape, in the forms the journal writes them.
func TestModuleByCode(t *testing.T) {
	type want struct {
		name   string
		group  ModuleGroup
		class  int // -1 when the code does not tell it
		rating string
		mount  Mount
		size   HardpointSize
	}
	for _, tc := range []struct {
		name  string
		codes map[string]want
	}{
		{"core_internal", map[string]want{
			"Int_Hyperdrive_Size5_Class5":            {"Frame Shift Drive", "frame_shift_drive", 5, "A", "", ""},
			"int_hyperdrive_overcharge_size6_class3": {"Frame Shift Drive with Supercruise Overcharge", "frame_shift_drive", 6, "C", "", ""},
			"$int_powerplant_size2_class1_name;":     {"Power Plant", "power_plant", 2, "E", "", ""},
			"Int_PowerPlant_Size2_Class1_free":       {"Power Plant", "power_plant", 2, "E", "", ""},
			"Int_Engine_Size3_Class5_Fast":           {"Enhanced Performance Thrusters", "thrusters", 3, "A", "", ""},
			"int_sensors_size4_class2":               {"Sensors", "sensors", 4, "D", "", ""},
		}},
		{"optional_internal", map[string]want{
			"Int_FuelScoop_Size6_Class5":               {"Fuel Scoop", "fuel_scoop", 6, "A", "", ""},
			"Int_ShieldGenerator_Size5_Class3_Fast":    {"Bi-Weave Shield Generator", "shield_generator", 5, "C", "", ""},
			"Int_PassengerCabin_Size6_Class3":          {"First Class Passenger Cabin", "passenger_cabin", 6, "C", "", ""},
			"Int_PassengerCabin_Size4_Class1":          {"Economy Class Passenger Cabin", "passenger_cabin", 4, "E", "", ""},
			"Int_DroneControl_Collection_Size1_Class5": {"Collector Limpet Controller", "collector_limpet_controller", 1, "A", "", ""},
		}},
		{"own_class_letters", map[string]want{
			"Int_BuggyBay_Size2_Class1":                {"Planetary Vehicle Hangar", "planetary_vehicle_hangar", 2, "H", "", ""},
			"Int_BuggyBay_Size6_Class2":                {"Planetary Vehicle Hangar", "planetary_vehicle_hangar", 6, "G", "", ""},
			"Int_FighterBay_Size5_Class1":              {"Vessel Hangar", "vessel_hangar", 5, "D", "", ""},
			"Int_mkii_passengercabin_size4_class2":     {"Mark II Business Class Passenger Cabin", "passenger_cabin", 4, "C", "", ""},
			"Int_CorrosionProofCargoRack_Size1_Class2": {"Corrosion Resistant Cargo Rack", "cargo_rack", 1, "F", "", ""},
		}},
		{"hardpoint_with_mount_and_size", map[string]want{
			"Hpt_PulseLaser_Gimbal_Medium":   {"Pulse Laser", "pulse_laser", 2, "", MountGimballed, SizeMedium},
			"hpt_beamlaser_turret_large":     {"Beam Laser", "beam_laser", 3, "", MountTurreted, SizeLarge},
			"Hpt_Railgun_Fixed_Medium_Burst": {"Imperial Hammer", "rail_gun", 2, "", MountFixed, SizeMedium},
			"Hpt_MultiCannon_Fixed_Huge":     {"Multi-Cannon", "multi_cannon", 4, "", MountFixed, SizeHuge},
			"Hpt_ATMultiCannon_Fixed_Large":  {"Anti-Xeno Multi-Cannon", "ax_multi_cannon", 3, "", MountFixed, SizeLarge},
			"Hpt_ATMultiCannon_Gimbal_Large": {"Enhanced Anti-Xeno Multi-Cannon", "ax_multi_cannon", 3, "", MountGimballed, SizeLarge},
			"Hpt_PulseLaser_Fixed_Small":     {"Pulse Laser", "pulse_laser", 1, "", MountFixed, SizeSmall},
		}},
		{"utility", map[string]want{
			"Hpt_HeatSinkLauncher_Turret_Tiny":   {"Heat Sink Launcher", "heat_sink_launcher", 0, "", "", SizeTiny},
			"Hpt_PlasmaPointDefence_Turret_Tiny": {"Point Defence", "point_defence", 0, "", "", SizeTiny},
			"Hpt_ShieldBooster_Size0_Class5":     {"Shield Booster", "shield_booster", 0, "A", "", ""},
			"Hpt_CargoScanner_Size0_Class3":      {"Manifest Scanner", "manifest_scanner", 0, "C", "", ""},
		}},
		{"hull_armour", map[string]want{
			"Python_Armour_Grade3":                {"Military Grade Composite", "armour", 1, "", "", ""},
			"Federation_Dropship_Armour_Reactive": {"Reactive Surface Composite", "armour", 1, "", "", ""},
			"SideWinder_Armour_Grade1":            {"Lightweight Alloy", "armour", 1, "", "", ""},
			"anacondamkii_armour_grade1":          {"Ablative Lightweight Alloy", "armour", 1, "", "", ""},
			"anacondamkii_armour_grade1_default":  {"Lightweight Alloy", "armour", 1, "", "", ""},
		}},
		{"no_rating_in_the_code", map[string]want{
			"Int_DockingComputer_Advanced":       {"Advanced Docking Computer", "docking_computer", -1, "", "", ""},
			"Int_GuardianFSDBooster_Size5":       {"Guardian FSD Booster", "guardian_fsd_booster", 5, "", "", ""},
			"Int_SupercruiseAssist":              {"Supercruise Assist", "supercruise_assist", -1, "", "", ""},
			"Hpt_BeamLaser_Fixed_Empire_Fighter": {"Beam Laser", "beam_laser", -1, "", "", ""},
			"python_cockpit":                     {"Cockpit Canopy", "cockpit", -1, "", "", ""},
			"ModularCargoBayDoor":                {"Cargo Hatch", "cargo_hatch", -1, "", "", ""},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for code, w := range tc.codes {
				m, ok := ModuleByCode(code)
				if !ok {
					t.Errorf("ModuleByCode(%q) is not found", code)
					continue
				}
				if m.Code != Normalize(code) || m.Name != w.name || m.Group != w.group {
					t.Errorf("ModuleByCode(%q) = %q %q in %q, want %q %q in %q", code, m.Code, m.Name, m.Group, Normalize(code), w.name, w.group)
				}
				class := -1
				if m.HasClass {
					class = m.Class
				}
				if class != w.class || m.Rating != w.rating || m.Mount != w.mount || m.Size != w.size {
					t.Errorf("ModuleByCode(%q): class %d rating %q mount %q size %q, want %d %q %q %q",
						code, class, m.Rating, m.Mount, m.Size, w.class, w.rating, w.mount, w.size)
				}
			}
		})
	}
	t.Run("unknown_code", func(t *testing.T) {
		for _, code := range []string{"Int_MadeUpModule_Size3_Class2", "", "$;", "hpt_", "made_up_armour_", "_armour_grade1"} {
			m, ok := ModuleByCode(code)
			if ok {
				t.Errorf("ModuleByCode(%q) = %+v, want not found", code, m)
			}
			if m != (Module{Code: Normalize(code)}) {
				t.Errorf("ModuleByCode(%q) = %+v, want only the code in normal form", code, m)
			}
		}
	})
}

// TestOwnLettersAreFewAndNeeded checks the rows that carry their own letters:
// each letter is one the standard rule would not give.
func TestOwnLettersAreFewAndNeeded(t *testing.T) {
	letters := moduleLetters()
	if len(letters) == 0 {
		t.Fatal("no row carries its own letters, but some kinds need them")
	}
	for stem, ls := range letters {
		for n, l := range ls {
			if standardRating[n] == l {
				t.Errorf("row %s: class %d's letter %s is what the rule gives already", stem, n, l)
			}
		}
	}
	if !slices.Contains(moduleStems(), "int_buggybay") {
		t.Error("the table has no row int_buggybay")
	}
}

// TestModuleClassesAndRatingsAreBounded checks that every class and rating
// ModuleByCode can give is inside the bounds and the letters gamedata
// exports, which a tool's schema takes as its enum and its bounds.
func TestModuleClassesAndRatingsAreBounded(t *testing.T) {
	want := []string{"A", "B", "C", "D", "E", "F", "G", "H", "I"}
	got := AllModuleRatings()
	if !slices.Equal(got, want) {
		t.Fatalf("AllModuleRatings() = %v, want %v", got, want)
	}
	got[0] = "Z"
	if AllModuleRatings()[0] != "A" {
		t.Error("AllModuleRatings returned a slice its caller can change")
	}
	for n, l := range standardRating {
		if !slices.Contains(want, l) {
			t.Errorf("the standard rule gives class %d the letter %q, which is not a rating", n, l)
		}
	}
	for stem, ls := range moduleLetters() {
		for n, l := range ls {
			if !slices.Contains(want, l) {
				t.Errorf("row %s gives class %d the letter %q, which is not a rating", stem, n, l)
			}
		}
	}
	if _, err := parseLetters("1=J"); err == nil {
		t.Error(`parseLetters("1=J") read a letter that is not a rating`)
	}
	for size, class := range hardpointClass {
		if class < MinModuleClass || class > MaxModuleClass {
			t.Errorf("a %s hardpoint has class %d, outside %d to %d", size, class, MinModuleClass, MaxModuleClass)
		}
	}
	for _, code := range []string{"int_powerplant_size8_class5", "hpt_shieldbooster_size0_class5", "hpt_pulselaser_fixed_huge", "sidewinder_armour_grade1"} {
		m, ok := ModuleByCode(code)
		if !ok || !m.HasClass || m.Class < MinModuleClass || m.Class > MaxModuleClass || (m.Rating != "" && !slices.Contains(want, m.Rating)) {
			t.Errorf("ModuleByCode(%q) = %+v, %v; want a class from %d to %d and a rating of AllModuleRatings", code, m, ok, MinModuleClass, MaxModuleClass)
		}
	}
}

// TestFindModule checks the loose lookup of a typed module name.
func TestFindModule(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		for _, name := range []string{"Frame Shift Drive", "Pulse Laser", "Bi-Weave Shield Generator"} {
			if got, ok, _ := FindModule(name); !ok || got != name {
				t.Errorf("FindModule(%q) = %q, %v, want itself", name, got, ok)
			}
		}
	})
	t.Run("loose", func(t *testing.T) {
		for typed, want := range map[string]string{
			"frame shift drive":             "Frame Shift Drive",
			"FRAMESHIFTDRIVE":               "Frame Shift Drive",
			"bi weave shield generator":     "Bi-Weave Shield Generator",
			" auto field maintenance unit ": "Auto Field-Maintenance Unit",
		} {
			if got, ok, _ := FindModule(typed); !ok || got != want {
				t.Errorf("FindModule(%q) = %q, %v, want %q", typed, got, ok, want)
			}
		}
	})
	// A name with an "s" too many or too few on a word finds its module.
	t.Run("a_final_s", func(t *testing.T) {
		for typed, want := range map[string]string{
			"Pulse Lasers":         "Pulse Laser",
			"frame shifts drives":  "Frame Shift Drive",
			"Thruster":             "Thrusters",
			"Agile Boost Thruster": "Agile Boost Thrusters",
		} {
			if got, ok, _ := FindModule(typed); !ok || got != want {
				t.Errorf("FindModule(%q) = %q, %v, want %q", typed, got, ok, want)
			}
		}
	})
	t.Run("unknown_gets_suggestions", func(t *testing.T) {
		got, ok, sugg := FindModule("pulse lazer")
		if ok || got != "" {
			t.Errorf("FindModule(pulse lazer) = %q, %v, want no match", got, ok)
		}
		if !slices.Contains(sugg, "Pulse Laser") {
			t.Errorf("FindModule(pulse lazer) suggests %q, want Pulse Laser among them", sugg)
		}
		if _, ok, sugg := FindModule("!!!"); ok || len(sugg) != 0 {
			t.Errorf("FindModule(!!!) = %v, %q, want no match and no suggestion", ok, sugg)
		}
	})
}

// TestFindModuleGroup checks the loose lookup of a typed group name.
func TestFindModuleGroup(t *testing.T) {
	t.Run("exact", func(t *testing.T) {
		for name, want := range map[string]ModuleGroup{
			"Frame Shift Drive": "frame_shift_drive",
			"Multi-Cannon":      "multi_cannon",
			"Pulse Laser":       "pulse_laser",
		} {
			if got, ok, _ := FindModuleGroup(name); !ok || got != want {
				t.Errorf("FindModuleGroup(%q) = %q, %v, want %q", name, got, ok, want)
			}
		}
	})
	t.Run("loose", func(t *testing.T) {
		for typed, want := range map[string]ModuleGroup{
			"multi cannon":      "multi_cannon",
			"frame_shift_drive": "frame_shift_drive",
			"SHIELD GENERATOR":  "shield_generator",
		} {
			if got, ok, _ := FindModuleGroup(typed); !ok || got != want {
				t.Errorf("FindModuleGroup(%q) = %q, %v, want %q", typed, got, ok, want)
			}
		}
	})
	// A name with an "s" too many or too few on a word finds its kind.
	t.Run("a_final_s", func(t *testing.T) {
		for typed, want := range map[string]ModuleGroup{
			"Pulse Lasers":       "pulse_laser",
			"multi-cannons":      "multi_cannon",
			"Thruster":           "thrusters",
			"shields generators": "shield_generator",
		} {
			if got, ok, _ := FindModuleGroup(typed); !ok || got != want {
				t.Errorf("FindModuleGroup(%q) = %q, %v, want %q", typed, got, ok, want)
			}
		}
	})
	// A word that is no kind's name but fits one kind's name by its words
	// finds that kind.
	t.Run("one_kind_by_its_words", func(t *testing.T) {
		for typed, want := range map[string]ModuleGroup{
			"interdictor":       "frame_shift_drive_interdictor",
			"field maintenance": "auto_field_maintenance_unit",
			"collector limpets": "collector_limpet_controller",
			"hatch breaker":     "hatch_breaker_limpet_controller",
		} {
			if got, ok, sugg := FindModuleGroup(typed); !ok || got != want || sugg != nil {
				t.Errorf("FindModuleGroup(%q) = %q, %v, %q, want %q", typed, got, ok, sugg, want)
			}
		}
	})
	// A word that names several kinds finds none, and suggests every kind it
	// names, in the groups' order, however many there are.
	t.Run("several_kinds_are_suggested", func(t *testing.T) {
		got, ok, sugg := FindModuleGroup("limpet controller")
		if ok || got != "" {
			t.Errorf("FindModuleGroup(limpet controller) = %q, %v, want none", got, ok)
		}
		want := []string{
			"Collector Limpet Controller", "Fuel Transfer Limpet Controller", "Hatch Breaker Limpet Controller",
			"Prospector Limpet Controller", "Repair Limpet Controller", "Decontamination Limpet Controller",
			"Recon Limpet Controller", "Research Limpet Controller", "Multi Limpet Controller",
		}
		if !slices.Equal(sugg, want) {
			t.Errorf("FindModuleGroup(limpet controller) suggests %q, want %q", sugg, want)
		}
		if _, _, sugg := FindModuleGroup("lasers"); !slices.Equal(sugg, []string{"Pulse Laser", "Burst Laser", "Beam Laser", "Mining Laser"}) {
			t.Errorf("FindModuleGroup(lasers) suggests %q, want the four lasers", sugg)
		}
	})
	t.Run("unknown_gets_suggestions", func(t *testing.T) {
		got, ok, sugg := FindModuleGroup("multi canon")
		if ok || got != "" {
			t.Errorf("FindModuleGroup(multi canon) = %q, %v, want no match", got, ok)
		}
		if !slices.Contains(sugg, "Multi-Cannon") {
			t.Errorf("FindModuleGroup(multi canon) suggests %q, want Multi-Cannon among them", sugg)
		}
	})
	if ModuleGroup("not_a_group").Valid() || ModuleGroup("not_a_group").Name() != "" {
		t.Error("an unknown group is valid or has a name")
	}
}

// TestFindModuleGroups checks the lookup of every kind a typed word names.
func TestFindModuleGroups(t *testing.T) {
	limpets := []ModuleGroup{
		"collector_limpet_controller", "fuel_transfer_limpet_controller", "hatch_breaker_limpet_controller",
		"prospector_limpet_controller", "repair_limpet_controller", "decontamination_limpet_controller",
		"recon_limpet_controller", "research_limpet_controller", "multi_limpet_controller",
	}
	lasers := []ModuleGroup{"pulse_laser", "burst_laser", "beam_laser", "mining_laser"}
	for _, tc := range []struct {
		name string
		// typed maps each word to the kinds it names.
		typed map[string][]ModuleGroup
	}{
		// A kind's own name, matched loosely, names that kind alone.
		{"a_kinds_name", map[string][]ModuleGroup{
			"Pulse Laser":                 {"pulse_laser"},
			"collector limpet controller": {"collector_limpet_controller"},
			"MULTI-CANNON":                {"multi_cannon"},
		}},
		// A word that fits the names of several kinds by their words names
		// each of them, in the groups' order.
		{"several_kinds_by_their_words", map[string][]ModuleGroup{
			"limpet controller": limpets,
			"laser":             lasers,
			"Limpet":            limpets,
		}},
		// A final "s" is dropped from each word of both, whether the word
		// is a kind's name or fits several.
		{"with_a_final_s", map[string][]ModuleGroup{
			"Pulse Lasers":       {"pulse_laser"},
			"Thruster":           {"thrusters"},
			"limpet controllers": limpets,
			"lasers":             lasers,
			"limpetcontrollers":  limpets,
		}},
		// A kind's own name never names another kind, though other kinds'
		// names hold it.
		{"a_kinds_own_name_wins", map[string][]ModuleGroup{
			"cannon":           {"cannon"},
			"Cannons":          {"cannon"},
			"shield generator": {"shield_generator"},
			"multi-cannon":     {"multi_cannon"},
		}},
		// A kind's common abbreviation names that kind, though a longer
		// kind's name holds it as a word; that word with more of the longer
		// name still fits the longer kind.
		{"an_abbreviation", map[string][]ModuleGroup{
			"FSD":                  {"frame_shift_drive"},
			"fsd":                  {"frame_shift_drive"},
			"FSDs":                 {"frame_shift_drive"},
			"fsd booster":          {"guardian_fsd_booster"},
			"Guardian FSD Booster": {"guardian_fsd_booster"},
		}},
		// An abbreviation inside a longer name is written out, and the name
		// then names the kind whose own name it is. A name it does not make a
		// kind's own name is read by its words as typed, so "fsd booster"
		// still names the booster.
		{"an_abbreviation_inside_a_name", map[string][]ModuleGroup{
			"FSD interdictor":       {"frame_shift_drive_interdictor"},
			"fsd Interdictors":      {"frame_shift_drive_interdictor"},
			"FSDs-interdictor":      {"frame_shift_drive_interdictor"},
			"fsd booster":           {"guardian_fsd_booster"},
			"Guardian FSD Booster":  {"guardian_fsd_booster"},
			"guardian fsd boosters": {"guardian_fsd_booster"},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for typed, want := range tc.typed {
				got, sugg := FindModuleGroups(typed)
				if !slices.Equal(got, want) || sugg != nil {
					t.Errorf("FindModuleGroups(%q) = %q, %q, want %q and no suggestion", typed, got, sugg, want)
				}
			}
		})
	}
	// Every abbreviation names a valid kind, is written as abbreviationKey
	// gives it, is no kind's name, and is a word of another kind's name, the
	// one reason it is listed.
	t.Run("abbreviations_are_whole", func(t *testing.T) {
		for _, a := range groupAbbreviations {
			if !a.group.Valid() {
				t.Errorf("abbreviation %q names %q, not a kind", a.abbreviation, a.group)
			}
			if abbreviationKey(a.abbreviation) != a.abbreviation {
				t.Errorf("abbreviation %q is not written as abbreviationKey gives it", a.abbreviation)
			}
			held := false
			for _, g := range ModuleGroups() {
				if abbreviationKey(g.Name()) == a.abbreviation {
					t.Errorf("abbreviation %q is the name of %q", a.abbreviation, g)
				}
				if g != a.group && slices.Contains(droppingS(wordsOf(g.Name())), a.abbreviation) {
					held = true
				}
			}
			if !held {
				t.Errorf("abbreviation %q is a word of no other kind's name, so it need not be listed", a.abbreviation)
			}
		}
	})
	// A word that fits nothing names no kind, and gets the closest names.
	t.Run("fits_nothing", func(t *testing.T) {
		got, sugg := FindModuleGroups("limpet controler")
		if got != nil {
			t.Errorf("FindModuleGroups(limpet controler) = %q, want none", got)
		}
		if len(sugg) == 0 || len(sugg) > match.MaxSuggestions {
			t.Errorf("FindModuleGroups(limpet controler) suggests %q, want 1 to %d of the closest names", sugg, match.MaxSuggestions)
		}
		for _, typed := range []string{"", "!!!", "s", "laser cannon"} {
			if got, _ := FindModuleGroups(typed); got != nil {
				t.Errorf("FindModuleGroups(%q) = %q, want none", typed, got)
			}
		}
	})
}

// TestModuleGroupNamed checks the lookup of the one kind whose own name a
// typed name is.
func TestModuleGroupNamed(t *testing.T) {
	found := func(t *testing.T, typed map[string]ModuleGroup) {
		t.Helper()
		for name, want := range typed {
			if got, ok := ModuleGroupNamed(name); !ok || got != want {
				t.Errorf("ModuleGroupNamed(%q) = %q, %v, want %q", name, got, ok, want)
			}
		}
	}
	none := func(t *testing.T, typed ...string) {
		t.Helper()
		for _, name := range typed {
			if got, ok := ModuleGroupNamed(name); ok || got != "" {
				t.Errorf("ModuleGroupNamed(%q) = %q, %v, want none", name, got, ok)
			}
		}
	}
	t.Run("its_name", func(t *testing.T) {
		typed := map[string]ModuleGroup{}
		for _, g := range ModuleGroups() {
			typed[g.Name()] = g
		}
		found(t, typed)
	})
	t.Run("loosely", func(t *testing.T) {
		found(t, map[string]ModuleGroup{
			"frame shift drive":    "frame_shift_drive",
			"FRAMESHIFTDRIVE":      "frame_shift_drive",
			"multi cannon":         "multi_cannon",
			" shield-generator ":   "shield_generator",
			"guardian fsd booster": "guardian_fsd_booster",
		})
	})
	t.Run("with_a_final_s", func(t *testing.T) {
		found(t, map[string]ModuleGroup{
			"frame shift drives": "frame_shift_drive",
			"Pulse Lasers":       "pulse_laser",
			"Thruster":           "thrusters",
			"shields generators": "shield_generator",
			"Cannons":            "cannon",
		})
	})
	// An abbreviation is no kind's own name: FindModuleGroups reads it, in
	// a later step.
	t.Run("not_an_abbreviation", func(t *testing.T) {
		none(t, "FSD", "fsd", "FSDs", "FSD (SCO)", "FSD interdictor")
	})
	// A word that only fits a kind's name by its words, or several kinds'
	// names, is no kind's own name.
	t.Run("not_by_its_words", func(t *testing.T) {
		none(t, "limpet controller", "limpet controllers", "laser", "interdictor", "hatch breaker", "Shard Cannon", "fsd booster")
	})
	t.Run("no_kind", func(t *testing.T) {
		none(t, "", "!!!", "s", "pulse lazer", "frame shift drive with supercruise overcharge", "Bi-Weave Shield Generator")
	})
}

// TestAKindsNameIsAModuleOfThatKind checks that every module whose name is a
// kind's own name is of that kind, so that reading the word as the kind can
// never hide the module of that name.
func TestAKindsNameIsAModuleOfThatKind(t *testing.T) {
	named := 0
	for _, r := range modules.get().rows {
		g, ok := ModuleGroupNamed(r.name)
		if !ok {
			continue
		}
		named++
		if g != r.group {
			t.Errorf("module %s is named %q, the name of the kind %q, but is of the kind %q", r.stem, r.name, g, r.group)
		}
	}
	if named == 0 {
		t.Fatal("no module is named as its kind; the test checks nothing")
	}
}

// TestWriteOutAbbreviations checks that the abbreviations of the table are
// written out wherever they stand in a typed name, and nothing else is.
func TestWriteOutAbbreviations(t *testing.T) {
	writes := func(t *testing.T, typed map[string]string) {
		t.Helper()
		for name, want := range typed {
			if got, changed := WriteOutAbbreviations(name); !changed || got != want {
				t.Errorf("WriteOutAbbreviations(%q) = %q, %v, want %q, true", name, got, changed, want)
			}
		}
	}
	t.Run("alone", func(t *testing.T) {
		writes(t, map[string]string{"FSD": "Frame Shift Drive", " FSD ": " Frame Shift Drive "})
	})
	t.Run("any_case", func(t *testing.T) {
		writes(t, map[string]string{"fsd": "Frame Shift Drive", "Fsd": "Frame Shift Drive", "fSd": "Frame Shift Drive"})
	})
	t.Run("with_a_final_s", func(t *testing.T) {
		writes(t, map[string]string{"FSDs": "Frame Shift Drive", "fsds": "Frame Shift Drive", "FSDS": "Frame Shift Drive"})
	})
	// Inside a longer name each abbreviation is written out and the rest is
	// kept as typed, so the name then matches Spansh's name of the drive
	// with supercruise overcharge, and no other model, loosely.
	t.Run("inside_a_name", func(t *testing.T) {
		writes(t, map[string]string{
			"FSD (SCO)":            "Frame Shift Drive (SCO)",
			"fsd interdictor":      "Frame Shift Drive interdictor",
			"Guardian FSD Booster": "Guardian Frame Shift Drive Booster",
			"FSD/FSD":              "Frame Shift Drive/Frame Shift Drive",
			// Bytes that are not UTF-8 stand between words and are kept.
			"\xff fsd\xff": "\xff Frame Shift Drive\xff",
		})
		spansh := []string{
			"Frame Shift Drive",
			"Frame Shift Drive (SCO)",
			"Mk II Supercharge Optimised Frame Shift Drive (SCO)",
			"Guardian FSD Booster",
		}
		for _, typed := range []string{"FSD (SCO)", "fsd sco", "FSDs (SCO)", "FSD-SCO"} {
			written, _ := WriteOutAbbreviations(typed)
			if got, ok, _ := match.Match(written, spansh); !ok || got != "Frame Shift Drive (SCO)" {
				t.Errorf("WriteOutAbbreviations(%q) = %q, which matches %q, %v, want Frame Shift Drive (SCO)", typed, written, got, ok)
			}
		}
	})
	t.Run("nothing_to_write_out", func(t *testing.T) {
		for _, name := range []string{
			"", "!!!", "Frame Shift Drive", "Frame Shift Drive (SCO)", "Pulse Laser",
			"fsdx", "xfsd", "f s d", "FSDss", "Void Opals", "\xff",
		} {
			if got, changed := WriteOutAbbreviations(name); changed || got != name {
				t.Errorf("WriteOutAbbreviations(%q) = %q, %v, want it as typed and false", name, got, changed)
			}
		}
	})
}

// FuzzWriteOutAbbreviations checks that no typed name makes
// WriteOutAbbreviations panic, that a name it does not change comes back as
// typed, that it changes a name exactly when a word of the name is an
// abbreviation of the table, and that a name written out has nothing left to
// write out.
func FuzzWriteOutAbbreviations(f *testing.F) {
	for _, seed := range []string{
		"", " ", "FSD", "fsd", "FSDs", "FSD (SCO)", "fsd interdictor", "Guardian FSD Booster",
		"Frame Shift Drive", "f s d", "FSD's", "\xff", "\xfffsd\xff", "\u0130fsd", "fsd\u0301", "\uff26\uff33\uff24",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, name string) {
		written, changed := WriteOutAbbreviations(name)
		if !changed && written != name {
			t.Fatalf("WriteOutAbbreviations(%q) = %q, false: changed but says not", name, written)
		}
		hasAbbreviation := slices.ContainsFunc(wordsOf(name), func(w string) bool {
			_, ok := abbreviated(w)
			return ok
		})
		if changed != hasAbbreviation {
			t.Fatalf("WriteOutAbbreviations(%q) changed %v, but a word of it is an abbreviation: %v", name, changed, hasAbbreviation)
		}
		if again, changedAgain := WriteOutAbbreviations(written); changedAgain || again != written {
			t.Fatalf("WriteOutAbbreviations(%q) = %q, which still writes out to %q", name, written, again)
		}
	})
}

// FuzzModuleByCode checks that no code makes the lookup panic, and that what
// it returns is whole: the same for every form of a code, a name and a valid
// group when found, and only values the rules can give.
func FuzzModuleByCode(f *testing.F) {
	for _, seed := range []string{
		"", "_", "__", "$;", "hpt", "hpt_", "hpt__fixed", "int_", "_armour_", "x_armour_", "armour_",
		"_cockpit", "cockpit", "modularcargobaydoorfdl", "Int_Hyperdrive_Size5_Class5",
		"$int_powerplant_size2_class1_name;", "Hpt_PulseLaser_Gimbal_Medium", "Python_Armour_Grade3",
		"int_buggybay_size2_class9", "int_x_size99999_class1", "hpt_beamlaser_tiny_huge_fixed_turret",
		"Int_PassengerCabin_Size6_Class4", "size1_class1", "\xff_size1", "İnt_hyperdrive_size5_class5",
	} {
		f.Add(seed)
	}
	ratings := []string{"", "A", "B", "C", "D", "E", "F", "G", "H", "I"}
	mounts := []Mount{"", MountFixed, MountGimballed, MountTurreted}
	sizes := []HardpointSize{"", SizeTiny, SizeSmall, SizeMedium, SizeLarge, SizeHuge}
	f.Fuzz(func(t *testing.T, code string) {
		m, ok := ModuleByCode(code)
		again, okAgain := ModuleByCode(Normalize(code))
		if m != again || ok != okAgain {
			t.Fatalf("ModuleByCode(%q) = %+v, %v, but its normal form gives %+v, %v", code, m, ok, again, okAgain)
		}
		if m.Code != Normalize(code) {
			t.Fatalf("ModuleByCode(%q).Code = %q, want the normal form", code, m.Code)
		}
		if !ok {
			if m != (Module{Code: m.Code}) {
				t.Fatalf("ModuleByCode(%q) is not found but gives %+v", code, m)
			}
			return
		}
		if m.Name == "" || !m.Group.Valid() || m.Stem == "" {
			t.Fatalf("ModuleByCode(%q) = %+v: found without a name, a group or a stem", code, m)
		}
		if !slices.Contains(ratings, m.Rating) || !slices.Contains(mounts, m.Mount) || !slices.Contains(sizes, m.Size) {
			t.Fatalf("ModuleByCode(%q) = %+v: a rating, mount or size the rules cannot give", code, m)
		}
		if (m.HasClass && m.Class < 0) || (!m.HasClass && m.Class != 0) {
			t.Fatalf("ModuleByCode(%q) = %+v: class %d with HasClass %v", code, m, m.Class, m.HasClass)
		}
		if m.Mount != "" && (m.Size == "" || m.Size == SizeTiny || !strings.HasPrefix(m.Code, "hpt_")) {
			t.Fatalf("ModuleByCode(%q) = %+v: a mount on a code that is not a hardpoint", code, m)
		}
	})
}

// TestModulesOfUpdate450 checks the module codes the game's update 4.5.0.0
// added, as EDDI's develop branch gives them: the six new codes are found
// with their names, groups and what the rules read from their codes, the
// Emissions Sink Stabiliser with EDDI's rating F for its class 3; the
// Copperhead's five armour codes are found by the generic armour rows; the
// four new kinds are found by their own names, and "FSD" still names Frame
// Shift Drive alone; and the two names spelled as Frontier's notes spell
// them, not as EDDI does, are listed as written by hand.
func TestModulesOfUpdate450(t *testing.T) {
	type want struct {
		name   string
		group  ModuleGroup
		class  int // -1 when the code does not tell it
		rating string
		mount  Mount
		size   HardpointSize
	}
	for code, w := range map[string]want{
		"Hpt_ScanJammer":                               {"Scanner Scrambler", "scanner_scrambler", -1, "", "", ""},
		"Hpt_ManifestScanNeutraliser":                  {"Manifest Scan Neutraliser", "manifest_scan_neutraliser", -1, "", "", ""},
		"Hpt_FsdDestabiliserMineLauncher_Fixed_Small":  {"FSD Destabiliser Mine Launcher", "fsd_destabiliser_mine_launcher", 1, "", MountFixed, SizeSmall},
		"Hpt_FsdDestabiliserMineLauncher_Fixed_Medium": {"FSD Destabiliser Mine Launcher", "fsd_destabiliser_mine_launcher", 2, "", MountFixed, SizeMedium},
		"Hpt_FSDDestabiliserMineLauncher_Fixed_Large":  {"FSD Destabiliser Mine Launcher", "fsd_destabiliser_mine_launcher", 3, "", MountFixed, SizeLarge},
		"Int_SilentRunning_MkII_Size2_Class3":          {"Emissions Sink Stabiliser", "emissions_sink_stabiliser", 2, "F", "", ""},
		"MediumSmuggler01_Armour_Grade1":               {"Lightweight Alloy", "armour", 1, "", "", ""},
		"MediumSmuggler01_Armour_Grade2":               {"Reinforced Alloy", "armour", 1, "", "", ""},
		"MediumSmuggler01_Armour_Grade3":               {"Military Grade Composite", "armour", 1, "", "", ""},
		"MediumSmuggler01_Armour_Mirrored":             {"Mirrored Surface Composite", "armour", 1, "", "", ""},
		"MediumSmuggler01_Armour_Reactive":             {"Reactive Surface Composite", "armour", 1, "", "", ""},
	} {
		for _, form := range []string{code, strings.ToLower(code), "$" + strings.ToLower(code) + "_name;"} {
			m, ok := ModuleByCode(form)
			if !ok {
				t.Errorf("ModuleByCode(%q) is not found", form)
				continue
			}
			if m.Name != w.name || m.Group != w.group {
				t.Errorf("ModuleByCode(%q) = %q in %q, want %q in %q", form, m.Name, m.Group, w.name, w.group)
			}
			class := -1
			if m.HasClass {
				class = m.Class
			}
			if class != w.class || m.Rating != w.rating || m.Mount != w.mount || m.Size != w.size {
				t.Errorf("ModuleByCode(%q): class %d rating %q mount %q size %q, want %d %q %q %q",
					form, class, m.Rating, m.Mount, m.Size, w.class, w.rating, w.mount, w.size)
			}
		}
	}

	t.Run("kinds_by_their_names", func(t *testing.T) {
		for name, g := range map[string]ModuleGroup{
			"Scanner Scrambler":              "scanner_scrambler",
			"manifest scan neutralisers":     "manifest_scan_neutraliser",
			"FSD Destabiliser Mine Launcher": "fsd_destabiliser_mine_launcher",
			"emissions sink stabiliser":      "emissions_sink_stabiliser",
		} {
			if got, ok := ModuleGroupNamed(name); !ok || got != g {
				t.Errorf("ModuleGroupNamed(%q) = %q, %v; want %q", name, got, ok, g)
			}
			if groups, _ := FindModuleGroups(name); !slices.Equal(groups, []ModuleGroup{g}) {
				t.Errorf("FindModuleGroups(%q) = %v, want %q alone", name, groups, g)
			}
			if found, ok, _ := FindModule(name); !ok || found != g.Name() {
				t.Errorf("FindModule(%q) = %q, %v; want %q", name, found, ok, g.Name())
			}
		}
		for name, want := range map[string][]ModuleGroup{
			"FSD":           {"frame_shift_drive"},
			"fsd booster":   {"guardian_fsd_booster"},
			"mine launcher": {"mine_launcher"},
		} {
			if groups, _ := FindModuleGroups(name); !slices.Equal(groups, want) {
				t.Errorf("FindModuleGroups(%q) = %v, want %v", name, groups, want)
			}
		}
	})

	t.Run("names_written_by_hand", func(t *testing.T) {
		got := theManifest.get().Tables["modules"].HandWrittenRows
		if want := []string{"hpt_fsddestabiliserminelauncher", "int_silentrunning_mkii"}; !slices.Equal(got, want) {
			t.Errorf("the module table's hand-written rows are %q, want %q", got, want)
		}
	})
}
