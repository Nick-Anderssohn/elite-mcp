package gamedata

import (
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Nick-Anderssohn/elite-mcp/internal/match"
)

// buildsAtStart is how often each table had been built when the tests
// started: after the package was initialised, before any test ran.
var buildsAtStart map[string]int

func TestMain(m *testing.M) {
	buildsAtStart = map[string]int{
		"modules":               modules.builds,
		"power_plants":          powerPlants.builds,
		"star_classes":          starClasses.builds,
		"materials":             materials.builds,
		"engineers":             engineers.builds,
		"engineer_offers":       engineerOffers.builds,
		"blueprints":            blueprints.builds,
		"experimental_effects":  experimentalEffects.builds,
		"ranks":                 ranks.builds,
		"powerplay_goods":       powerplayGoods.builds,
		"synthesis":             synthesis.builds,
		"organic_species":       organicSpecies.builds,
		"organic_genera":        organicGenera.builds,
		"frame_shift_drives":    frameShiftDrives.builds,
		"guardian_fsd_boosters": guardianFSDBoosters.builds,
		"manifest":              theManifest.builds,
	}
	os.Exit(m.Run())
}

// TestNothingLoadsBeforeFirstUse checks that initialising the package reads
// no table: every table and the manifest were still unbuilt when the tests
// started. And that a lazy value is not built by being made.
func TestNothingLoadsBeforeFirstUse(t *testing.T) {
	for name, n := range buildsAtStart {
		if n != 0 {
			t.Errorf("table %s was built %d times before any test ran, want 0", name, n)
		}
	}
	calls := 0
	l := newLazy(func() (*moduleIndex, error) { calls++; return loadModules(dataFiles) })
	if calls != 0 || l.builds != 0 {
		t.Fatalf("making a lazy table built it: calls=%d builds=%d", calls, l.builds)
	}
	if _, ok := l.get().byCode("int_hyperdrive_size5_class5"); !ok {
		t.Fatal("the fresh module table does not know int_hyperdrive_size5_class5")
	}
	if calls != 1 || l.builds != 1 {
		t.Errorf("after the first use: calls=%d builds=%d, want 1 and 1", calls, l.builds)
	}
}

// TestTablesLoadOnce checks that each table is built once, however often it
// is used.
func TestTablesLoadOnce(t *testing.T) {
	for range 3 {
		ModuleByCode("int_powerplant_size2_class1")
		FindModule("pulse laser")
		StockPowerCapacity("int_powerplant_size2_class1")
		StockPowerPlantCodes()
		StarClassOf("K")
		StarClasses()
		MaterialBySymbol("arsenic")
		FindMaterial("arsenic")
		AllMaterials()
		EngineerByID(300100)
		FindEngineer("The Dweller")
		AllEngineers()
		OffersOf(300100)
		OffersFor("frame_shift_drive")
		BlueprintByJournal(fsdLongRangeGrade5, "")
		FindBlueprint("frame_shift_drive", "Increased Range")
		BlueprintsFor("frame_shift_drive")
		AllBlueprints()
		EffectBySymbol("special_fsd_heavy")
		FindEffect("frame_shift_drive", "Mass Manager")
		EffectsFor("frame_shift_drive")
		AllEffects()
		RankName("combat", 3)
		TopRank("empire")
		IsPowerplayGood("restrictedpackage")
		AllSynthesisRecipes()
		FindSynthesisKinds("FSD Injection")
		SpeciesBySymbol("$Codex_Ent_Tubus_01_Name;")
		GenusBySymbol("$Codex_Ent_Tubus_Genus_Name;")
		Genera()
		FrameShiftDriveByCode("int_hyperdrive_size5_class5")
		FindFrameShiftDrive("6A SCO")
		FrameShiftDrives()
		FrameShiftDriveNames()
		GuardianFSDBoosterByCode("int_guardianfsdbooster_size1")
		GuardianFSDBoosters()
		AcceptedDifferences("modules")
	}
	for name, builds := range map[string]int{
		"modules":               modules.builds,
		"power_plants":          powerPlants.builds,
		"star_classes":          starClasses.builds,
		"materials":             materials.builds,
		"engineers":             engineers.builds,
		"engineer_offers":       engineerOffers.builds,
		"blueprints":            blueprints.builds,
		"experimental_effects":  experimentalEffects.builds,
		"ranks":                 ranks.builds,
		"powerplay_goods":       powerplayGoods.builds,
		"synthesis":             synthesis.builds,
		"organic_species":       organicSpecies.builds,
		"organic_genera":        organicGenera.builds,
		"frame_shift_drives":    frameShiftDrives.builds,
		"guardian_fsd_boosters": guardianFSDBoosters.builds,
		"manifest":              theManifest.builds,
	} {
		if builds != 1 {
			t.Errorf("table %s was built %d times, want 1", name, builds)
		}
	}

	calls := 0
	l := newLazy(func() (int, error) { calls++; return 7, nil })
	for range 5 {
		if got := l.get(); got != 7 {
			t.Fatalf("get() = %d, want 7", got)
		}
	}
	if calls != 1 {
		t.Errorf("build ran %d times, want 1", calls)
	}
}

// TestBrokenTableFailsOnFirstUse checks that a table that cannot be read
// stops the program at its first use, with the table's problem, rather than
// answering from an empty table.
func TestBrokenTableFailsOnFirstUse(t *testing.T) {
	l := newLazy(func() (int, error) { return 0, os.ErrNotExist })
	defer func() {
		r := recover()
		if s, _ := r.(string); !strings.Contains(s, "gamedata:") {
			t.Errorf("recovered %v, want a gamedata panic", r)
		}
	}()
	l.get()
	t.Error("get on a broken table did not panic")
}

// TestTableIntegrity checks each table against its rules and its manifest
// entry: every key is in normal form and used once; every required column is
// filled; every reference to another table resolves; and the manifest has an
// entry for the table that names every column.
func TestTableIntegrity(t *testing.T) {
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	checks := map[string]func(t *testing.T, rows []row){
		"modules":               checkModuleRows,
		"power_plants":          checkPowerPlantRows,
		"star_classes":          checkStarClassRows,
		"materials":             checkMaterialRows,
		"engineers":             checkEngineerRows,
		"engineer_offers":       checkEngineerOfferRows,
		"blueprints":            checkBlueprintRows,
		"experimental_effects":  checkEffectRows,
		"ranks":                 checkRankRows,
		"powerplay_goods":       checkPowerplayGoodRows,
		"synthesis":             checkSynthesisRows,
		"organic_species":       checkOrganicSpeciesRows,
		"organic_genera":        checkOrganicGenusRows,
		"frame_shift_drives":    checkFrameShiftDriveRows,
		"guardian_fsd_boosters": checkGuardianFSDBoosterRows,
	}
	if len(checks) != len(tableDefs) {
		t.Fatalf("%d tables have checks, but there are %d tables", len(checks), len(tableDefs))
	}
	for _, d := range tableDefs {
		t.Run(d.name, func(t *testing.T) {
			rows, err := readTable(dataFiles, d)
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) == 0 {
				t.Fatal("the table has no rows")
			}
			if len(d.key) == 0 {
				t.Fatal("the table names no key column")
			}
			for _, k := range d.key {
				if !slices.Contains(d.columnNames(), k) {
					t.Fatalf("the key column %q is not a column", k)
				}
			}
			seen := map[string]int{}
			for _, r := range rows {
				for _, c := range d.columns {
					if c.required && r.fields[c.name] == "" {
						t.Errorf("line %d: required column %s is empty", r.line, c.name)
					}
				}
				key := d.keyOf(r)
				if key != Normalize(key) || key != strings.TrimSpace(key) {
					t.Errorf("line %d: key %q is not in normal form", r.line, key)
				}
				if first, dup := seen[key]; dup {
					t.Errorf("line %d: key %q is used on line %d too", r.line, key, first)
				}
				seen[key] = r.line
			}

			entry, ok := man.Tables[d.name]
			if !ok {
				t.Fatalf("the manifest has no entry for table %s", d.name)
			}
			if entry.File != d.file {
				t.Errorf("the manifest names file %q, want %q", entry.File, d.file)
			}
			var named []string
			for c := range entry.Columns {
				named = append(named, c)
			}
			want := d.columnNames()
			slices.Sort(named)
			slices.Sort(want)
			if !slices.Equal(named, want) {
				t.Errorf("the manifest names columns %q, want %q", named, want)
			}
			for c, mc := range entry.Columns {
				if (mc.Source == "") == !mc.WrittenByHand {
					t.Errorf("column %s: want exactly one of a source and written_by_hand", c)
				}
				if mc.WrittenByHand && len(mc.AgreeingSources) < 2 {
					t.Errorf("column %s is written by hand from %d agreeing sources, want at least 2", c, len(mc.AgreeingSources))
				}
				for _, s := range mc.AgreeingSources {
					if _, ok := man.Sources[s]; !ok {
						t.Errorf("column %s names source %q, which the manifest does not list", c, s)
					}
				}
			}
			for _, u := range entry.UnsureRows {
				if _, ok := seen[u.Key]; !ok || u.Reason == "" {
					t.Errorf("unsure row %q: want a key of the table and a reason", u.Key)
				}
			}
			for _, k := range entry.HandWrittenRows {
				if _, ok := seen[k]; !ok {
					t.Errorf("hand-written row %q is not a key of the table", k)
				}
			}
			for _, a := range entry.AcceptedDifferences {
				if _, ok := man.Sources[a.Source]; !ok || a.Code != Normalize(a.Code) || a.Field == "" || a.Reason == "" {
					t.Errorf("accepted difference %+v: want a listed source, a code in normal form, a field and a reason", a)
				}
			}
			checks[d.name](t, rows)
		})
	}
}

// checkModuleRows checks what is particular to the module table: every
// group is one of the closed list and every group has a row; every letters
// field reads; and no code can find two rows, because rows of one base stem
// that keep as many parts differ in a part of the same kind.
func checkModuleRows(t *testing.T, rows []row) {
	used := map[ModuleGroup]bool{}
	var parsed []parsedCode
	for _, r := range rows {
		g := ModuleGroup(r.fields["group"])
		if !g.Valid() {
			t.Errorf("line %d: group %q is not a module group", r.line, g)
		}
		used[g] = true
		if _, err := parseLetters(r.fields["letters"]); err != nil {
			t.Errorf("line %d: %v", r.line, err)
		}
		parsed = append(parsed, parseCode(r.fields["stem"]))
	}
	for _, g := range ModuleGroups() {
		if !used[g] {
			t.Errorf("group %s has no module", g)
		}
	}
	for i, a := range parsed {
		for j := i + 1; j < len(parsed); j++ {
			b := parsed[j]
			if a.base == b.base && len(a.parts) == len(b.parts) && !partsConflict(a.parts, b.parts) {
				t.Errorf("rows %q and %q could both match one code", rows[i].fields["stem"], rows[j].fields["stem"])
			}
		}
	}
	names := map[string]bool{}
	for _, g := range ModuleGroups() {
		if names[g.Name()] || g != ModuleGroup(Normalize(string(g))) {
			t.Errorf("group %s: its key is not in normal form or its name %q is used twice", g, g.Name())
		}
		names[g.Name()] = true
	}
}

// partsConflict reports whether a and b each hold a part of one kind with
// different values, so that no code has both.
func partsConflict(a, b []string) bool {
	for _, x := range a {
		kx, vx, _ := strings.Cut(x, ":")
		for _, y := range b {
			ky, vy, _ := strings.Cut(y, ":")
			if kx == ky && vx != vy {
				return true
			}
		}
	}
	return false
}

// checkPowerPlantRows checks what is particular to the power plant table:
// 42 rows; every code and alias is a power plant in the module table; an
// alias is in normal form and is no row's code.
func checkPowerPlantRows(t *testing.T, rows []row) {
	if len(rows) != 42 {
		t.Errorf("%d rows, want 42", len(rows))
	}
	codes := map[string]bool{}
	for _, r := range rows {
		codes[r.fields["code"]] = true
	}
	for _, r := range rows {
		for _, code := range []string{r.fields["code"], r.fields["alias"]} {
			if code == "" {
				continue
			}
			m, ok := ModuleByCode(code)
			if !ok || m.Group != "power_plant" {
				t.Errorf("line %d: %q is not a power plant in the module table", r.line, code)
			}
		}
		if a := r.fields["alias"]; a != "" && (a != Normalize(a) || codes[a]) {
			t.Errorf("line %d: alias %q is not in normal form, or is a row's code", r.line, a)
		}
	}
}

// checkStarClassRows checks what is particular to the star class table: a
// star has a kind and a code that is not a star has none and cannot be
// scooped. That each kind is one of search's is checked in app.
func checkStarClassRows(t *testing.T, rows []row) {
	for _, r := range rows {
		star, kind, scoop := r.fields["star"], r.fields["kind"], r.fields["scoopable"]
		if (star == "yes") != (kind != "") || (star == "no" && scoop != "no") {
			t.Errorf("line %d: star=%q kind=%q scoopable=%q", r.line, star, kind, scoop)
		}
	}
}

// TestManifestNamesOnlyAllowedSourcesForCopies checks that every copied
// column comes from EDDI, EliteDangerousCore or EDEngineer under their
// licences, with the repository and the commit read; and that every other
// source is used only to check.
func TestManifestNamesOnlyAllowedSourcesForCopies(t *testing.T) {
	man, err := readManifest(dataFiles)
	if err != nil {
		t.Fatal(err)
	}
	allowed := map[string]string{"eddi": "Apache-2.0", "elitedangerouscore": "Apache-2.0", "edengineer": "MIT"}
	for id, s := range man.Sources {
		switch s.Use {
		case "copy":
			if allowed[id] == "" || s.Licence != allowed[id] {
				t.Errorf("source %s (%s) is marked for copying, but only EDDI, EliteDangerousCore and EDEngineer may be copied", id, s.Licence)
			}
			if s.Repository == "" || len(s.Commit) < 7 {
				t.Errorf("source %s: a source that is copied names its repository and commit", id)
			}
		case "check":
		default:
			t.Errorf("source %s: use %q, want copy or check", id, s.Use)
		}
	}
	for table, e := range man.Tables {
		for c, mc := range e.Columns {
			if mc.Source == "" {
				continue
			}
			if s, ok := man.Sources[mc.Source]; !ok || s.Use != "copy" {
				t.Errorf("table %s, column %s: copied from %q, which is not a source that may be copied", table, c, mc.Source)
			}
			if mc.Path == "" {
				t.Errorf("table %s, column %s: a copied column names the path it was copied from", table, c)
			}
		}
	}
}

// TestLoadersRejectBadFiles checks that each loader refuses a broken file
// with an error that names the problem.
func TestLoadersRejectBadFiles(t *testing.T) {
	file := func(name, body string) fstest.MapFS {
		return fstest.MapFS{"data/" + name: {Data: []byte(body)}}
	}
	modHead := "stem\tname\tgroup\tletters\n"
	ppHead := "code\tcapacity_mw\talias\n"
	starHead := "code\tstar\tkind\tscoopable\n"
	matHead := "symbol\tname\tcategory\tgrade\ttrader_group\tunsure\n"
	engHead := "id\tname\tsystem\tbody\tbase\ton_foot\thow_found\thow_invited\thow_unlocked\thow_rank_raised\tunsure\n"
	eng := func(id, onFoot string) string {
		return id + "\tA Name\tA System\tA Body\tA Base\t" + onFoot + "\tFound.\tInvited.\tUnlocked.\tRaised.\t\n"
	}
	offHead := "engineer_id\tmodule_group\tmax_grade\tunsure\n"
	bpHead := "family\tmodule_group\tname\tjournal_names\tids\ttop_grade\tgrade_1\tgrade_2\tgrade_3\tgrade_4\tgrade_5\tmerc_coin\tunsure\n"
	// bpFamily is a family's own row with a top grade, a recipe of grade 1
	// and a Merc Coin cost.
	bpFamily := func(key, top, grade1, merc string) string {
		return key + "\t\tA Name\t\t\t" + top + "\t" + grade1 + "\t\t\t\t\t" + merc + "\t\n"
	}
	// bpGroup is a family's row for a module group with ids and journal
	// names.
	bpGroup := func(key, group, ids, names string) string {
		return key + "\t" + group + "\tA Name\t" + names + "\t" + ids + "\t\t\t\t\t\t\t\t\n"
	}
	fxHead := "symbol\tname\tmodule_groups\tingredients\tunsure\n"
	rankHead := "ladder\tnumber\tname\n"
	goodHead := "code\n"
	synHead := "kind\tgrade\tname\teffect\tingredients\tunsure\n"
	speciesHead := "species\tvalue\tgenus\tunsure\n"
	generaHead := "genus\tother_keys\tname\tunsure\n"
	driveHead := "code\tfuel_power\tfuel_multiplier\tmax_fuel_t\tneutron_factor\talias\tmax_fuel_one_source\n"
	boosterHead := "code\tbonus_ly\n"
	load := map[string]func(fstest.MapFS) error{
		"modules":               func(f fstest.MapFS) error { _, err := loadModules(f); return err },
		"power_plants":          func(f fstest.MapFS) error { _, err := loadPowerPlants(f); return err },
		"star_classes":          func(f fstest.MapFS) error { _, err := loadStarClasses(f); return err },
		"materials":             func(f fstest.MapFS) error { _, err := loadMaterials(f); return err },
		"engineers":             func(f fstest.MapFS) error { _, err := loadEngineers(f); return err },
		"engineer_offers":       func(f fstest.MapFS) error { _, err := loadEngineerOffers(f); return err },
		"blueprints":            func(f fstest.MapFS) error { _, err := loadBlueprints(f); return err },
		"experimental_effects":  func(f fstest.MapFS) error { _, err := loadEffects(f); return err },
		"ranks":                 func(f fstest.MapFS) error { _, err := loadRanks(f); return err },
		"powerplay_goods":       func(f fstest.MapFS) error { _, err := loadPowerplayGoods(f); return err },
		"synthesis":             func(f fstest.MapFS) error { _, err := loadSynthesis(f); return err },
		"organic_species":       func(f fstest.MapFS) error { _, err := loadOrganicSpecies(f); return err },
		"organic_genera":        func(f fstest.MapFS) error { _, err := loadOrganicGenera(f); return err },
		"frame_shift_drives":    func(f fstest.MapFS) error { _, err := loadFrameShiftDrives(f); return err },
		"guardian_fsd_boosters": func(f fstest.MapFS) error { _, err := loadGuardianFSDBoosters(f); return err },
		"manifest":              func(f fstest.MapFS) error { _, err := readManifest(f); return err },
	}
	for _, tc := range []struct {
		name, table string
		fs          fstest.MapFS
		want        string
	}{
		{"missing_file", "modules", fstest.MapFS{}, "modules"},
		{"no_header", "modules", file("modules.tsv", "# only a comment\n"), "no header"},
		{"wrong_header", "modules", file("modules.tsv", "stem\tname\n"), "header"},
		{"wrong_field_count", "modules", file("modules.tsv", modHead+"a\tb\n"), "fields"},
		{"empty_required", "modules", file("modules.tsv", modHead+"a\t\tcannon\t\n"), "empty"},
		{"bad_letters", "modules", file("modules.tsv", modHead+"a\tA\tcannon\t1=Z\n"), "letters"},
		{"twice_letters", "modules", file("modules.tsv", modHead+"a\tA\tcannon\t1=H 1=G\n"), "twice"},
		{"bad_capacity", "power_plants", file("power_plants.tsv", ppHead+"a\tmany\t\n"), "positive"},
		{"twice_code", "power_plants", file("power_plants.tsv", ppHead+"a\t1\t\na\t2\t\n"), "twice"},
		{"missing_pp_file", "power_plants", fstest.MapFS{}, "power_plants"},
		{"bad_star", "star_classes", file("star_classes.tsv", starHead+"k\tmaybe\tk\tyes\n"), "yes or no"},
		{"bad_scoopable", "star_classes", file("star_classes.tsv", starHead+"k\tyes\tk\tmaybe\n"), "yes or no"},
		{"star_without_kind", "star_classes", file("star_classes.tsv", starHead+"k\tyes\t\tyes\n"), "kind"},
		{"twice_star", "star_classes", file("star_classes.tsv", starHead+"k\tyes\tk\tyes\nk\tyes\tk\tyes\n"), "twice"},
		{"missing_star_file", "star_classes", fstest.MapFS{}, "star_classes"},
		{"bad_category", "materials", file("materials.tsv", matHead+"iron\tIron\telement\t1\t4\t\n"), "category"},
		{"grade_not_a_number", "materials", file("materials.tsv", matHead+"iron\tIron\traw\tone\t4\t\n"), "grade"},
		{"grade_too_high", "materials", file("materials.tsv", matHead+"iron\tIron\traw\t6\t4\t\n"), "grade"},
		{"grade_too_low", "materials", file("materials.tsv", matHead+"iron\tIron\traw\t0\t4\t\n"), "grade"},
		{"twice_material", "materials", file("materials.tsv", matHead+"iron\tIron\traw\t1\t4\t\niron\tIron\traw\t1\t4\t\n"), "twice"},
		{"missing_material_file", "materials", fstest.MapFS{}, "materials"},
		{"engineer_id_not_a_number", "engineers", file("engineers.tsv", engHead+eng("three", "no")), "id"},
		{"engineer_id_negative", "engineers", file("engineers.tsv", engHead+eng("-300000", "no")), "id"},
		{"bad_on_foot", "engineers", file("engineers.tsv", engHead+eng("300000", "maybe")), "yes or no"},
		{"engineer_without_text", "engineers", file("engineers.tsv", engHead+"300000\tA\tB\tC\tD\tno\tFound.\t\tUnlocked.\tRaised.\t\n"), "empty"},
		{"twice_engineer", "engineers", file("engineers.tsv", engHead+eng("300000", "no")+eng("300000", "no")), "twice"},
		{"missing_engineer_file", "engineers", fstest.MapFS{}, "engineers"},
		{"offer_id_not_a_number", "engineer_offers", file("engineer_offers.tsv", offHead+"felicity\tframe_shift_drive\t5\t\n"), "engineer_id"},
		{"offer_bad_group", "engineer_offers", file("engineer_offers.tsv", offHead+"300100\tjump_drive\t5\t\n"), "module_group"},
		{"offer_grade_too_high", "engineer_offers", file("engineer_offers.tsv", offHead+"300100\tframe_shift_drive\t6\t\n"), "max_grade"},
		{"offer_grade_too_low", "engineer_offers", file("engineer_offers.tsv", offHead+"300100\tframe_shift_drive\t0\t\n"), "max_grade"},
		{"offer_grade_not_a_number", "engineer_offers", file("engineer_offers.tsv", offHead+"300100\tframe_shift_drive\tfive\t\n"), "max_grade"},
		{"twice_offer", "engineer_offers", file("engineer_offers.tsv", offHead+"300100\tframe_shift_drive\t5\t\n300100\tframe_shift_drive\t3\t\n"), "twice"},
		{"missing_offer_file", "engineer_offers", fstest.MapFS{}, "engineer_offers"},
		{"blueprint_top_grade_not_a_number", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "five", "", "")), "top_grade"},
		{"blueprint_top_grade_too_high", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "6", "", "")), "top_grade"},
		{"blueprint_bad_recipe", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "iron", "")), "recipe"},
		{"blueprint_count_zero", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "iron:0", "")), "recipe"},
		{"blueprint_material_twice", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "iron:1 iron:2", "")), "twice"},
		{"blueprint_recipe_above_top", "blueprints", file("blueprints.tsv", bpHead+"x\t\tX\t\t\t1\tiron:1\tiron:1\t\t\t\t\t\n"), "top grade"},
		{"blueprint_merc_coin_without_recipe", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "1:10")), "Merc Coin"},
		{"blueprint_bad_merc_coin", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "iron:1", "one:10")), "merc_coin"},
		{"blueprint_family_twice", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpFamily("x", "5", "", "")), "twice"},
		{"blueprint_family_not_journal_form", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x_y", "5", "", "")), "journal name"},
		{"blueprint_group_before_family", "blueprints", file("blueprints.tsv", bpHead+bpGroup("x", "armour", "", "")), "before"},
		{"blueprint_bad_group", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpGroup("x", "jump_drive", "", "")), "module_group"},
		{"blueprint_group_twice", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpGroup("x", "armour", "", "")+bpGroup("x", "armour", "", "")), "twice"},
		{"blueprint_group_row_fills_a_family_column", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+"x\tarmour\tX\t\t\t5\t\t\t\t\t\t\t\n"), "top_grade"},
		{"blueprint_family_row_fills_a_group_column", "blueprints", file("blueprints.tsv", bpHead+"x\t\tX\txarmour\t\t5\t\t\t\t\t\t\t\n"), "journal_names"},
		{"blueprint_bad_id", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpGroup("x", "armour", "1:many", "")), "ids"},
		{"blueprint_id_grade_too_high", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpGroup("x", "armour", "6:1", "")), "ids"},
		{"blueprint_id_above_top", "blueprints", file("blueprints.tsv", bpHead+"x\t\tX\t\t\t1\t\t\t\t\t\t\t\n"+bpGroup("x", "armour", "2:1", "")), "top grade"},
		{"blueprint_id_twice", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpGroup("x", "armour", "1:7 2:7", "")), "twice"},
		{"blueprint_journal_name_of_two", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpFamily("y", "5", "", "")+bpGroup("y", "armour", "", "x")), "two families"},
		{"blueprint_journal_name_not_journal_form", "blueprints", file("blueprints.tsv", bpHead+bpFamily("x", "5", "", "")+bpGroup("x", "armour", "", "x_y")), "journal name"},
		{"missing_blueprint_file", "blueprints", fstest.MapFS{}, "blueprints"},
		{"effect_bad_group", "experimental_effects", file("experimental_effects.tsv", fxHead+"special_x\tX\tjump_drive\t\t\n"), "module_groups"},
		{"effect_group_twice", "experimental_effects", file("experimental_effects.tsv", fxHead+"special_x\tX\tarmour armour\t\t\n"), "twice"},
		{"effect_bad_recipe", "experimental_effects", file("experimental_effects.tsv", fxHead+"special_x\tX\tarmour\tiron:x\t\n"), "recipe"},
		{"effect_symbol_not_normal", "experimental_effects", file("experimental_effects.tsv", fxHead+"Special_X\tX\tarmour\t\t\n"), "normal form"},
		{"effect_twice", "experimental_effects", file("experimental_effects.tsv", fxHead+"special_x\tX\tarmour\t\t\nspecial_x\tX\tarmour\t\t\n"), "twice"},
		{"missing_effect_file", "experimental_effects", fstest.MapFS{}, "experimental_effects"},
		{"rank_number_not_a_number", "ranks", file("ranks.tsv", rankHead+"combat\tthree\tCompetent\n"), "number"},
		{"rank_number_below_zero", "ranks", file("ranks.tsv", rankHead+"combat\t-1\tHarmless\n"), "number"},
		{"rank_ladder_not_normal", "ranks", file("ranks.tsv", rankHead+"Combat\t0\tHarmless\n"), "normal form"},
		{"rank_twice", "ranks", file("ranks.tsv", rankHead+"combat\t0\tHarmless\ncombat\t0\tHarmless\n"), "twice"},
		{"rank_gap", "ranks", file("ranks.tsv", rankHead+"combat\t0\tHarmless\ncombat\t2\tNovice\n"), "gap"},
		{"rank_not_from_zero", "ranks", file("ranks.tsv", rankHead+"combat\t1\tMostly Harmless\n"), "gap"},
		{"rank_without_a_name", "ranks", file("ranks.tsv", rankHead+"combat\t0\t\n"), "empty"},
		{"missing_rank_file", "ranks", fstest.MapFS{}, "ranks"},
		{"powerplay_good_not_normal", "powerplay_goods", file("powerplay_goods.tsv", goodHead+"RestrictedPackage\n"), "normal form"},
		{"powerplay_good_twice", "powerplay_goods", file("powerplay_goods.tsv", goodHead+"restrictedpackage\nrestrictedpackage\n"), "twice"},
		{"missing_powerplay_goods_file", "powerplay_goods", fstest.MapFS{}, "powerplay_goods"},
		{"synthesis_grade_not_a_word_of_three", "synthesis", file("synthesis.tsv", synHead+"x\tgood\tX\t\tiron:1\t\n"), "grade"},
		{"synthesis_grade_as_a_number", "synthesis", file("synthesis.tsv", synHead+"x\t1\tX\t\tiron:1\t\n"), "grade"},
		{"synthesis_no_ingredient", "synthesis", file("synthesis.tsv", synHead+"x\tbasic\tX\t\t\t\n"), "ingredients is empty"},
		{"synthesis_ingredient_twice", "synthesis", file("synthesis.tsv", synHead+"x\tbasic\tX\t\tiron:1 iron:2\t\n"), "iron is given twice"},
		{"synthesis_bad_recipe", "synthesis", file("synthesis.tsv", synHead+"x\tbasic\tX\t\tiron:0\t\n"), "recipe"},
		{"synthesis_kind_with_two_names", "synthesis", file("synthesis.tsv", synHead+"x\tbasic\tX\t\tiron:1\t\nx\tstandard\tx\t\tiron:1\t\n"), "two names"},
		{"synthesis_kind_not_the_key_of_its_name", "synthesis", file("synthesis.tsv", synHead+"y\tbasic\tX\t\tiron:1\t\n"), "not the key of its name"},
		{"synthesis_recipe_twice", "synthesis", file("synthesis.tsv", synHead+"x\tbasic\tX\t\tiron:1\t\nx\tbasic\tX\t\tnickel:1\t\n"), "x/basic is given twice"},
		{"missing_synthesis_file", "synthesis", fstest.MapFS{}, "synthesis"},
		{"organic_species_not_normal", "organic_species", file("organic_species.tsv", speciesHead+"$Codex_Ent_Tubus_01_Name;\t2415500\ttubus\t\n"), "normal form"},
		{"organic_species_twice", "organic_species", file("organic_species.tsv", speciesHead+"codex_ent_tubus_01\t2415500\ttubus\t\ncodex_ent_tubus_01\t2415500\ttubus\t\n"), "twice"},
		{"organic_species_value_not_a_number", "organic_species", file("organic_species.tsv", speciesHead+"codex_ent_tubus_01\tmany\ttubus\t\n"), "not a whole number above 0"},
		{"organic_species_value_a_fraction", "organic_species", file("organic_species.tsv", speciesHead+"codex_ent_tubus_01\t2415500.5\ttubus\t\n"), "not a whole number above 0"},
		{"organic_species_value_not_above_zero", "organic_species", file("organic_species.tsv", speciesHead+"codex_ent_tubus_01\t0\ttubus\t\n"), "not a whole number above 0"},
		{"organic_species_value_below_zero", "organic_species", file("organic_species.tsv", speciesHead+"codex_ent_tubus_01\t-2415500\ttubus\t\n"), "not a whole number above 0"},
		{"missing_organic_species_file", "organic_species", fstest.MapFS{}, "organic_species"},
		{"organic_genus_not_normal", "organic_genera", file("organic_genera.tsv", generaHead+"Tubus\t\tTubus\t\n"), "normal form"},
		{"organic_genus_not_reduced", "organic_genera", file("organic_genera.tsv", generaHead+"tubus_genus\t\tTubus\t\n"), "normal form"},
		{"organic_genus_twice", "organic_genera", file("organic_genera.tsv", generaHead+"tubus\t\tTubus\t\ntubus\t\tTubus\t\n"), "twice"},
		{"organic_genus_other_key_not_normal", "organic_genera", file("organic_genera.tsv", generaHead+"tubers\tTube\tTuber\t\n"), "normal form"},
		{"organic_genus_other_key_twice", "organic_genera", file("organic_genera.tsv", generaHead+"tubers\ttube\tTuber\t\ntubus\ttube\tTubus\t\n"), "twice"},
		{"organic_genus_other_key_is_a_key", "organic_genera", file("organic_genera.tsv", generaHead+"tubus\t\tTubus\t\ntubers\ttubus\tTuber\t\n"), "twice"},
		{"missing_organic_genera_file", "organic_genera", fstest.MapFS{}, "organic_genera"},
		{"drive_not_a_drive", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_powerplant_size5_class5\t2\t0.01\t5\t4\t\t\n"), "not the code of a frame shift drive"},
		{"drive_without_a_class", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_class5\t2\t0.01\t5\t4\t\t\n"), "not the code of a frame shift drive"},
		{"drive_without_a_rating", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5\t2\t0.01\t5\t4\t\t\n"), "not the code of a frame shift drive"},
		{"drive_of_no_known_rating", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class6\t2\t0.01\t5\t4\t\t\n"), "not the code of a frame shift drive"},
		{"drive_not_normal", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"Int_Hyperdrive_Size5_Class5\t2\t0.01\t5\t4\t\t\n"), "normal form"},
		{"drive_power_not_a_number", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\tmany\t0.01\t5\t4\t\t\n"), "fuel_power"},
		{"drive_power_nan", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\tNaN\t0.01\t5\t4\t\t\n"), "fuel_power"},
		{"drive_multiplier_zero", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0\t5\t4\t\t\n"), "fuel_multiplier"},
		{"drive_max_fuel_below_zero", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0.01\t-5\t4\t\t\n"), "max_fuel_t"},
		{"drive_max_fuel_empty", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0.01\t\t4\t\t\n"), "max_fuel_t is empty"},
		{"drive_neutron_factor_infinite", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0.01\t5\tInf\t\t\n"), "neutron_factor"},
		{"drive_twice", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0.01\t5\t4\t\t\nint_hyperdrive_size5_class5\t2\t0.01\t5\t4\t\t\n"), "code \"int_hyperdrive_size5_class5\" is given twice"},
		{"drive_alias_is_a_code", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0.01\t5\t4\t\t\nint_hyperdrive_size4_class5\t2\t0.01\t5\t4\tint_hyperdrive_size5_class5\t\n"), "is given twice"},
		{"drive_name_twice", "frame_shift_drives", file("frame_shift_drives.tsv", driveHead+"int_hyperdrive_size5_class5\t2\t0.01\t5\t4\t\t\nint_hyperdrive_size5_class5_free\t2\t0.01\t5\t4\t\t\n"), "name \"5A\" is given twice"},
		{"missing_drive_file", "frame_shift_drives", fstest.MapFS{}, "frame_shift_drives"},
		{"booster_not_normal", "guardian_fsd_boosters", file("guardian_fsd_boosters.tsv", boosterHead+"Int_GuardianFSDBooster_Size1\t4\n"), "normal form"},
		{"booster_twice", "guardian_fsd_boosters", file("guardian_fsd_boosters.tsv", boosterHead+"int_guardianfsdbooster_size1\t4\nint_guardianfsdbooster_size1\t4\n"), "twice"},
		{"booster_bonus_not_a_number", "guardian_fsd_boosters", file("guardian_fsd_boosters.tsv", boosterHead+"int_guardianfsdbooster_size1\tfour\n"), "positive"},
		{"booster_bonus_zero", "guardian_fsd_boosters", file("guardian_fsd_boosters.tsv", boosterHead+"int_guardianfsdbooster_size1\t0\n"), "positive"},
		{"missing_booster_file", "guardian_fsd_boosters", fstest.MapFS{}, "guardian_fsd_boosters"},
		{"missing_manifest", "manifest", fstest.MapFS{}, "manifest"},
		{"unknown_manifest_field", "manifest", file("manifest.json", `{"extra": 1}`), "unknown field"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := load[tc.table](tc.fs)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %v, want one that mentions %q", err, tc.want)
			}
		})
	}
}

// TestFindLoose checks the one helper every table's typed lookup uses.
func TestFindLoose(t *testing.T) {
	type entry struct{ id, name string }
	entries := []entry{{"a", "Pulse Laser"}, {"b", "Beam Laser"}}
	name := func(e entry) string { return e.name }
	if got, ok, _ := findLoose("beam-laser", entries, name); !ok || got.id != "b" {
		t.Errorf("findLoose(beam-laser) = %v, %v, want b", got, ok)
	}
	got, ok, sugg := findLoose("pulse lazer", entries, name)
	if ok || got != (entry{}) || !slices.Contains(sugg, "Pulse Laser") {
		t.Errorf("findLoose(pulse lazer) = %v, %v, %q, want no match and Pulse Laser suggested", got, ok, sugg)
	}
}

// TestFindDroppingS checks the second step of the four lookups that may
// drop a final "s": one name that fits is found, two that fit are both
// suggested, and with none the first step's suggestions are kept.
func TestFindDroppingS(t *testing.T) {
	type entry struct{ id, name string }
	entries := []entry{{"a", "Pulse Laser"}, {"b", "Beam Laser"}, {"c", "Gold"}, {"d", "Golds"}}
	name := func(e entry) string { return e.name }
	first := []string{"from the first step"}
	if got, ok, sugg := findDroppingS("pulse lasers", entries, name, first); !ok || got.id != "a" || sugg != nil {
		t.Errorf("findDroppingS(pulse lasers) = %v, %v, %q, want a", got, ok, sugg)
	}
	if got, ok, sugg := findDroppingS("gold", entries, name, first); ok || got != (entry{}) || !slices.Equal(sugg, []string{"Gold", "Golds"}) {
		t.Errorf("findDroppingS(gold) = %v, %v, %q, want no match and both names suggested", got, ok, sugg)
	}
	if got, ok, sugg := findDroppingS("pulse lazer", entries, name, first); ok || got != (entry{}) || !slices.Equal(sugg, first) {
		t.Errorf("findDroppingS(pulse lazer) = %v, %v, %q, want no match and %q", got, ok, sugg, first)
	}
}

// TestOtherLookupsDropNoS checks that the lookups of an engineer, a
// blueprint and an experimental effect do not find a name with an "s" too
// many, though each finds the name itself: only the names of materials,
// modules, kinds of module and kinds of synthesis may differ by a final "s".
func TestOtherLookupsDropNoS(t *testing.T) {
	t.Run("engineer", func(t *testing.T) {
		if _, ok, _ := FindEngineer("Felicity Farseer"); !ok {
			t.Fatal("Felicity Farseer is not found")
		}
		if e, ok, _ := FindEngineer("Felicity Farseers"); ok {
			t.Errorf("FindEngineer(Felicity Farseers) found %q", e.Name)
		}
	})
	t.Run("blueprint", func(t *testing.T) {
		if _, ok, _ := FindBlueprint("frame_shift_drive", "Increased FSD Range"); !ok {
			t.Fatal("Increased FSD Range is not found")
		}
		if b, ok, _ := FindBlueprint("frame_shift_drive", "Increased FSD Ranges"); ok {
			t.Errorf("FindBlueprint(Increased FSD Ranges) found %q", b.Name)
		}
	})
	// A blueprint typed by some of its words is found by fitsWords, which
	// drops no "s" either.
	t.Run("blueprint_by_its_words", func(t *testing.T) {
		if _, ok, _ := FindBlueprint("frame_shift_drive", "Increased Range"); !ok {
			t.Fatal("Increased Range is not found")
		}
		if b, ok, _ := FindBlueprint("frame_shift_drive", "Increased Ranges"); ok {
			t.Errorf("FindBlueprint(Increased Ranges) found %q", b.Name)
		}
	})
	t.Run("effect", func(t *testing.T) {
		if _, ok, _ := FindEffect("frame_shift_drive", "Mass Manager"); !ok {
			t.Fatal("Mass Manager is not found")
		}
		if e, ok, _ := FindEffect("frame_shift_drive", "Mass Managers"); ok {
			t.Errorf("FindEffect(Mass Managers) found %q", e.Symbol)
		}
	})
}

// TestDroppingAnSKeepsNamesApart checks that no two names of the four
// lists whose lookups may drop a final "s" are equal once it is dropped,
// so the step can never pick between two real names: each name, typed as
// it is, finds itself alone by that step.
func TestDroppingAnSKeepsNamesApart(t *testing.T) {
	var materialNames []string
	for _, m := range AllMaterials() {
		materialNames = append(materialNames, m.Name)
	}
	var groupNames []string
	for _, g := range ModuleGroups() {
		groupNames = append(groupNames, g.Name())
	}
	_, synthesisKindNames := FindSynthesisKinds("")
	for _, tc := range []struct {
		name  string
		names []string
	}{
		{"materials", materialNames},
		{"modules", modules.get().names},
		{"module_groups", groupNames},
		{"synthesis_kinds", synthesisKindNames},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if len(tc.names) == 0 {
				t.Fatal("no names")
			}
			for _, n := range tc.names {
				if got, ok, fits := match.MatchDroppingS(n, tc.names); !ok || got != n {
					t.Errorf("%q fits %q once a final s is dropped", n, fits)
				}
			}
		})
	}
}
