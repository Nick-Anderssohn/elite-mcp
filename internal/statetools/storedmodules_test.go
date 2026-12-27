package statetools_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// storedModules is the tool's name, as a client calls it.
const storedModules = "stored_modules"

// storedModule returns a stored module at a place, with what the tables say
// of its code.
func storedModule(code string, place commander.StoredPlace, e commander.FittedEngineering) commander.StoredModule {
	m, ok := gamedata.ModuleByCode(code)
	return commander.StoredModule{Code: gamedata.Normalize(code), Module: m, InTable: ok, Place: place, Engineering: e}
}

// fromAList is the engineering a list of stored modules gives an engineered
// module: its blueprint, grade and progress, and no effect, which a list
// does not state.
func fromAList(blueprint string, grade int, progress float64) commander.FittedEngineering {
	return commander.FittedEngineering{
		Known: commander.KnownYes, Blueprint: commander.Some(blueprint), Grade: commander.Some(grade), Progress: commander.Some(progress),
		EffectKnown: commander.NotKnownSinceAChange,
	}
}

// storedPlain is the engineering of a stored module known to have none.
func storedPlain() commander.FittedEngineering {
	return commander.FittedEngineering{Known: commander.KnownYes, EffectKnown: commander.KnownYes}
}

// storedModulesView is a view of the stored modules given, the list written
// at Abraham Lincoln, three lines applied since.
func storedModulesView(modules ...commander.StoredModule) commander.StoredModulesView {
	return commander.StoredModulesView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 30, FilesWalked: 2}},
		StoredModules: commander.StoredModules{
			Known: commander.KnownYes, ListedAt: storedListAt, QuotedTo: station("Sol", "Abraham Lincoln", solMarket),
			ChangesSinceList: 3, Modules: modules,
		},
	}
}

// storeroom is a view of eight stored modules: two 5A frame shift drives,
// one engineered at Abraham Lincoln and one plain at Hutton Orbital; a 4A
// and a 5D drive; a drive with supercruise overcharge, whose name is not
// "Frame Shift Drive" though its kind is; a fuel scoop at a station no line
// named; a pulse laser; and a module whose code no table holds.
func storeroom() commander.StoredModulesView {
	return storedModulesView(
		storedModule("int_hyperdrive_size5_class5", atSol, fromAList("FSD_LongRange", 5, 1)),
		storedModule("int_hyperdrive_size5_class5", atHutton, storedPlain()),
		storedModule("int_hyperdrive_size4_class5", atHutton, storedPlain()),
		storedModule("int_hyperdrive_size5_class2", atHutton, storedPlain()),
		storedModule("int_hyperdrive_overcharge_size5_class5", atHutton, storedPlain()),
		storedModule("int_fuelscoop_size3_class5", unnamed, storedPlain()),
		storedModule("hpt_pulselaser_gimbal_medium", atSol, storedPlain()),
		storedModule("int_madeup_size6_class5", atSol, storedPlain()),
	)
}

// codesOf returns the code of every row.
func codesOf(t *testing.T, got map[string]any) []any {
	t.Helper()
	return fieldsOf(rowsOf(t, got, "modules"), "code")
}

func TestStoredModulesBuildsOutput(t *testing.T) {
	t.Run("no_filter", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{})
		want := []any{
			"int_hyperdrive_size5_class5", "int_hyperdrive_size5_class5", "int_hyperdrive_size4_class5", "int_hyperdrive_size5_class2",
			"int_hyperdrive_overcharge_size5_class5", "int_fuelscoop_size3_class5", "hpt_pulselaser_gimbal_medium", "int_madeup_size6_class5",
		}
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, want) {
			t.Errorf("modules = %v, want every module in commander's order %v", codes, want)
		}
		if got["stored_total"] != 8.0 || got["total"] != 8.0 || got["page"] != 0.0 {
			t.Errorf("stored_total %v, total %v, page %v; want 8, 8 and 0", got["stored_total"], got["total"], got["page"])
		}
		if got["list_as_of"] != timestamp(storedListAt) || got["changes_since_list"] != 3.0 {
			t.Errorf("list_as_of %v, changes_since_list %v", got["list_as_of"], got["changes_since_list"])
		}
		if q := got["transfers_quoted_to"]; !reflect.DeepEqual(q, map[string]any{"system": "Sol", "station": "Abraham Lincoln"}) {
			t.Errorf("transfers_quoted_to = %v, want the list's station", q)
		}
		plain := rowsOf(t, got, "modules")[1]
		want2 := map[string]any{
			"name": "Frame Shift Drive", "class": 5.0, "rating": "A", "code": "int_hyperdrive_size5_class5",
			"system": "Alpha Centauri", "station": "Hutton Orbital", "in_transit": false, "engineering_not_known": false,
		}
		if !reflect.DeepEqual(plain, want2) {
			t.Errorf("the plain drive is %v, want %v", plain, want2)
		}
	})

	t.Run("by_kinds_own_name", func(t *testing.T) {
		// A kind's own name keeps every module of the kind: the four plain
		// drives and the one with supercruise overcharge.
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "frame shift drive"})
		want := []any{
			"int_hyperdrive_size5_class5", "int_hyperdrive_size5_class5", "int_hyperdrive_size4_class5", "int_hyperdrive_size5_class2",
			"int_hyperdrive_overcharge_size5_class5",
		}
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, want) {
			t.Errorf("modules = %v, want every frame shift drive, %v", codes, want)
		}
		if got["total"] != 5.0 || got["stored_total"] != 8.0 {
			t.Errorf("total %v, stored_total %v; want 5 and 8", got["total"], got["stored_total"])
		}

		// A module the tables know, and none of which is stored, is a filter
		// that keeps nothing: no error.
		_, got = answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "power plant"})
		if codes := codesOf(t, got); len(codes) != 0 || got["total"] != 0.0 || got["stored_total"] != 8.0 {
			t.Errorf("modules %v, total %v, stored_total %v; want none, 0 and 8", codes, got["total"], got["stored_total"])
		}
	})

	t.Run("by_kind", func(t *testing.T) {
		v := storedModulesView(
			storedModule("int_hyperdrive_overcharge_size5_class5", atHutton, storedPlain()),
			storedModule("int_fuelscoop_size3_class5", atSol, storedPlain()),
		)
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{"module": "frame shift drive"})
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, []any{"int_hyperdrive_overcharge_size5_class5"}) {
			t.Errorf("modules = %v, want the drive of that kind", codes)
		}
		_, got = answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "pulse laser"})
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, []any{"hpt_pulselaser_gimbal_medium"}) {
			t.Errorf("modules = %v, want the pulse laser", codes)
		}
	})

	t.Run("class", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"class": 5})
		want := []any{"int_hyperdrive_size5_class5", "int_hyperdrive_size5_class5", "int_hyperdrive_size5_class2", "int_hyperdrive_overcharge_size5_class5"}
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, want) {
			t.Errorf("modules = %v, want those of class 5 the tables know, %v", codes, want)
		}
		_, got = answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"class": 0})
		if codes := codesOf(t, got); len(codes) != 0 {
			t.Errorf("class 0 keeps %v, want none: no utility is stored", codes)
		}
	})

	t.Run("rating", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"rating": "D"})
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, []any{"int_hyperdrive_size5_class2"}) {
			t.Errorf("modules = %v, want the 5D drive", codes)
		}
	})

	t.Run("filters_together", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storeroom()}, storedModules, map[string]any{"module": "frame shift drive", "class": 5, "rating": "A"})
		rows := rowsOf(t, got, "modules")
		// The two plain 5A drives and the 5A drive with supercruise
		// overcharge.
		if !reflect.DeepEqual(fieldsOf(rows, "system"), []any{"Sol", "Alpha Centauri", "Alpha Centauri"}) {
			t.Errorf("modules are in %v, want the three 5A drives, in Sol and Alpha Centauri", fieldsOf(rows, "system"))
		}
		if got["total"] != 3.0 || got["stored_total"] != 8.0 {
			t.Errorf("total %v, stored_total %v; want 3 and 8", got["total"], got["stored_total"])
		}
	})

	t.Run("engineered", func(t *testing.T) {
		fromSlot := fromAList("FSD_LongRange", 4, 0.5)
		fromSlot.EffectKnown, fromSlot.Effect, fromSlot.EffectName = commander.KnownYes, commander.Some("special_fsd_heavy"), commander.Some("Mass Manager")
		codeOnly := fromAList("FSD_LongRange", 3, 0.25)
		codeOnly.EffectKnown, codeOnly.Effect = commander.KnownYes, commander.Some("special_fsd_heavy")
		v := storedModulesView(
			storedModule("int_hyperdrive_size5_class5", atSol, fromAList("FSD_LongRange", 5, 1)),
			storedModule("int_hyperdrive_size5_class5", atHutton, fromSlot),
			storedModule("int_hyperdrive_size5_class5", unnamed, codeOnly),
		)
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{})
		rows := rowsOf(t, got, "modules")
		listed := rows[0]
		want := map[string]any{
			"name": "Frame Shift Drive", "class": 5.0, "rating": "A", "code": "int_hyperdrive_size5_class5",
			"system": "Sol", "station": "Abraham Lincoln", "in_transit": false,
			"blueprint": "FSD_LongRange", "blueprint_name": "Increased FSD Range", "grade": 5.0, "grade_progress_percent": 100.0,
			"engineering_not_known": false,
		}
		if !reflect.DeepEqual(listed, want) {
			t.Errorf("the listed drive is %v, want %v", listed, want)
		}
		if rows[1]["experimental_effect"] != "Mass Manager" || rows[1]["grade"] != 4.0 || rows[1]["grade_progress_percent"] != 50.0 {
			t.Errorf("the drive stored out of a slot is %v, want its effect, Mass Manager, at grade 4 and 50 percent", rows[1])
		}
		if rows[2]["experimental_effect"] != "Mass Manager" {
			t.Errorf("an effect given by its code alone is %v, want the table's name, Mass Manager", rows[2]["experimental_effect"])
		}
		e := notKnownEntry(t, got, "modules[].experimental_effect")
		if why, _ := e["why"].(string); !strings.HasPrefix(why, "Not known for 1 engineered module listed:") {
			t.Errorf("why = %q, want it to count the one listed drive", why)
		}
	})

	t.Run("engineering_not_known", func(t *testing.T) {
		v := storedModulesView(storedModule("int_hyperdrive_size5_class5", atSol,
			commander.FittedEngineering{Known: commander.NotKnownSinceAChange, EffectKnown: commander.NotKnownSinceAChange}))
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{})
		row := rowsOf(t, got, "modules")[0]
		if row["engineering_not_known"] != true {
			t.Errorf("engineering_not_known = %v, want true", row["engineering_not_known"])
		}
		for _, absent := range []string{"blueprint", "blueprint_name", "grade", "grade_progress_percent", "experimental_effect"} {
			if _, ok := row[absent]; ok {
				t.Errorf("a module whose engineering is not known has %s: %v", absent, row)
			}
		}
		want := []string{"1 stored module has engineering that is not known; the game's next list of stored modules gives it. The game writes its list of stored modules when the player opens outfitting at any station."}
		if w := warningsOf(t, got); !reflect.DeepEqual(w, want) {
			t.Errorf("warnings = %q, want %q", w, want)
		}
		if n := notKnownParts(t, got); len(n) != 0 {
			t.Errorf("not_known = %v; the row and the warning say it", n)
		}
	})

	t.Run("in_transit", func(t *testing.T) {
		v := storedModulesView(
			storedModule("int_fuelscoop_size3_class5", moving, storedPlain()),
			storedModule("int_fuelscoop_size3_class5", commander.StoredPlace{InTransit: true}, storedPlain()),
		)
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{})
		rows := rowsOf(t, got, "modules")
		if rows[0]["in_transit"] != true || rows[0]["arrives_at"] != timestamp(arrivesAt) || rows[0]["station"] != "Abraham Lincoln" {
			t.Errorf("the module sent for is %v, want in transit to Abraham Lincoln, arriving at %s", rows[0], timestamp(arrivesAt))
		}
		for _, absent := range []string{"arrives_at", "system", "station", "transfer_cost_cr"} {
			if _, ok := rows[1][absent]; ok {
				t.Errorf("a module in transit with no line that sent for it has %s: %v", absent, rows[1])
			}
		}
	})

	t.Run("station_not_named", func(t *testing.T) {
		v := storedModulesView(storedModule("int_fuelscoop_size3_class5", unnamed, storedPlain()))
		v.StoredModules.Modules[0].TransferCost, v.StoredModules.Modules[0].TransferTime = commander.Some(int64(1500)), commander.Some(int64(600))
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{})
		row := rowsOf(t, got, "modules")[0]
		if row["system"] != "Barnard's Star" || row["transfer_cost_cr"] != 1500.0 || row["transfer_time_s"] != 600.0 {
			t.Errorf("the module is %v, want its system and the list's quote", row)
		}
		if _, ok := row["station"]; ok {
			t.Errorf("a station no line named has a station: %v", row)
		}
		if strings.Contains(fmt.Sprint(row), fmt.Sprint(uint64(unnamedMarket))) {
			t.Errorf("the row shows the market id: %v", row)
		}
		want := []string{"1 stored item is at a station no journal read names, so only its system is given."}
		if w := warningsOf(t, got); !reflect.DeepEqual(w, want) {
			t.Errorf("warnings = %q, want %q", w, want)
		}
	})

	t.Run("code_in_no_table", func(t *testing.T) {
		v := storedModulesView(storedModule("int_madeup_size6_class5", atSol, storedPlain()))
		_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{})
		row := rowsOf(t, got, "modules")[0]
		want := map[string]any{
			"code": "int_madeup_size6_class5", "system": "Sol", "station": "Abraham Lincoln", "in_transit": false,
			"engineering_not_known": false,
		}
		if !reflect.DeepEqual(row, want) {
			t.Errorf("the module is %v, want it shown by its code alone: %v", row, want)
		}
		w := warningsOf(t, got)
		if len(w) != 1 || !strings.Contains(w[0], "shown by their code alone") && !strings.Contains(w[0], "shown by its code alone") {
			t.Errorf("warnings = %q, want the one of a code in no table", w)
		}
		// Each filter leaves it out: the tables do not say what it is.
		for _, args := range []map[string]any{{"class": 6}, {"rating": "A"}, {"module": "shield generator"}} {
			_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, args)
			if codes := codesOf(t, got); len(codes) != 0 {
				t.Errorf("%v keeps %v, want none", args, codes)
			}
		}
	})

	t.Run("list_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack} {
			v := storedModulesView()
			v.StoredModules = commander.StoredModules{Known: k}
			_, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{"module": "frame shift drive"})
			if rows := rowsOf(t, got, "modules"); len(rows) != 0 {
				t.Errorf("%v: modules = %v, want an empty list", k, rows)
			}
			for _, absent := range []string{"list_as_of", "changes_since_list", "transfers_quoted_to", "stored_total", "total", "next_page"} {
				if _, ok := got[absent]; ok {
					t.Errorf("%v: %s is given", k, absent)
				}
			}
			e := notKnownEntry(t, got, "modules")
			if how, _ := e["how_to_get_it"].(string); !strings.Contains(how, "opens outfitting") {
				t.Errorf("%v: how_to_get_it = %q, want what makes the game write the list", k, how)
			}
			if k == commander.BeyondLookBack && !strings.Contains(e["why"].(string), "180 days") {
				t.Errorf("why = %q, want the look-back", e["why"])
			}
		}
	})

	t.Run("second_page", func(t *testing.T) {
		fake := &fakeTracker{modules: storeroom()}
		_, got := answerTo(t, fake, storedModules, map[string]any{"class": 5, "limit": 3, "page": 1})
		if codes := codesOf(t, got); !reflect.DeepEqual(codes, []any{"int_hyperdrive_overcharge_size5_class5"}) {
			t.Errorf("page 1 holds %v, want the fourth module of class 5", codes)
		}
		if got["page"] != 1.0 || got["total"] != 4.0 || got["stored_total"] != 8.0 {
			t.Errorf("page %v, total %v, stored_total %v; want 1, 4 and 8", got["page"], got["total"], got["stored_total"])
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("the last page has next_page %v", got["next_page"])
		}
		_, got = answerTo(t, fake, storedModules, map[string]any{"class": 5, "limit": 3})
		if got["next_page"] != 1.0 || len(codesOf(t, got)) != 3 {
			t.Errorf("page 0 holds %v with next_page %v, want three and 1", codesOf(t, got), got["next_page"])
		}
	})
}

// TestStoredModulesUnknownName checks that a word that names no module and
// no kind of module is an error result with the closest names, made before
// the tracker is asked.
func TestStoredModulesUnknownName(t *testing.T) {
	fake := &fakeTracker{modules: storeroom()}
	text := errorTextOf(t, fake, storedModules, map[string]any{"module": "frame shift driev"})
	for _, want := range []string{`No module or kind of module is named "frame shift driev"`, "The closest names are:", `"Frame Shift Drive"`, "call again with it in module"} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}
	text = errorTextOf(t, fake, storedModules, map[string]any{"module": "qqqqqqqqqqqqqqqq"})
	if !strings.Contains(text, "Call again without module to see every stored module") || strings.Contains(text, "closest") {
		t.Errorf("the error for a word like no name = %s", text)
	}
	if fake.calls != 0 {
		t.Errorf("the tracker was asked %d times, want none", fake.calls)
	}
}

// schemaOfStoredModules checks that stored_modules' class bounds and rating
// letters are gamedata's and its page limits commander's, and that the
// schema refuses what it limits.
func schemaOfStoredModules(t *testing.T) {
	fake := &fakeTracker{modules: storeroom()}
	cs, _ := connect(t, fake)
	props := viewOf(t, listedTool(t, cs, storedModules).InputSchema).Properties
	checkStoredPage(t, props)
	class := props["class"]
	if class.Minimum == nil || *class.Minimum != gamedata.MinModuleClass || class.Maximum == nil || *class.Maximum != gamedata.MaxModuleClass {
		t.Errorf("class minimum, maximum = %v, %v; want %d, %d", class.Minimum, class.Maximum, gamedata.MinModuleClass, gamedata.MaxModuleClass)
	}
	var ratings []any
	for _, r := range gamedata.AllModuleRatings() {
		ratings = append(ratings, r)
	}
	if !reflect.DeepEqual(props["rating"].Enum, ratings) {
		t.Errorf("rating enum = %v, want gamedata's %v", props["rating"].Enum, ratings)
	}
	if props["module"].Type != "string" {
		t.Errorf("module type = %v, want string", props["module"].Type)
	}
	keys := slices.Sorted(func(yield func(string) bool) {
		for k := range props {
			if !yield(k) {
				return
			}
		}
	})
	if !reflect.DeepEqual(keys, []string{"class", "limit", "module", "page", "rating"}) {
		t.Errorf("the schema has %v, want module, class, rating, limit and page", keys)
	}
	refusedUnasked(t, cs, fake, storedModules, []map[string]any{
		{"limit": commander.MaxStoredRows + 1}, {"limit": 0}, {"page": -1},
		{"class": gamedata.MinModuleClass - 1}, {"class": gamedata.MaxModuleClass + 1}, {"rating": "Z"},
	})
}

// storedModulesDescriptionRules checks what stored_modules' description must
// say.
func storedModulesDescriptionRules(t *testing.T) {
	descriptionRules(t, &fakeTracker{modules: storeroom()}, storedModules,
		"Lists the modules the player has in storage in Elite Dangerous",
		"english name, class and rating", "the game's code", "the system and station it is stored at", "in transit and when it arrives", // what it lists
		"blueprint", "experimental effect",
		"journal files on this pc", "changes nothing", "calls no outside service", // what it reads
		"as old as the player's last visit to outfitting", "store, retrieval, purchase, sale and fetch", // how old the list is
		"list_as_of", "changes_since_list",
		"transfers_quoted_to", "not to where the player is now", // where a transfer is quoted to
		"every journal file inside its look-back", "shown by its system alone, with a warning", // which files are read, and a station not named
		"the modified values of a stored module are not shown",
		"blueprint is the journal's own name", "blueprint_name is its english name", "a table bundled with the server", // which name is which
		"experimental_effect is the effect's name", "engineering_not_known",
		fmt.Sprintf("class keeps those of one class, %d to %d", gamedata.MinModuleClass, gamedata.MaxModuleClass), // the bounds, from gamedata
		"stored_total", "total, page and next_page",
		"as_of is the time of the newest journal line",
	)
}

// largestStoredModules is the most modules one page lists, every name long
// and every field present, with every warning kind.
func largestStoredModules(t *testing.T) {
	long := longText(60)
	group, blueprint := longestBlueprint()
	var modules []commander.StoredModule
	for i := range commander.MaxStoredRows {
		e := engineered(blueprint.Key, 5, 0.123456789)
		e.Effect, e.EffectName = commander.Some(long), commander.Some(long)
		modules = append(modules, commander.StoredModule{
			Code: long, InTable: true,
			Module: gamedata.Module{Name: long, Class: 8, HasClass: true, Rating: "A", Mount: gamedata.MountGimballed, Group: group},
			// A module at a station has no arrival, and one in transit no
			// quote: each is given here all the same, as the largest row.
			Place:        commander.StoredPlace{InTransit: true, ArrivesAt: commander.Some(arrivesAt), Station: station(long, long, commander.MarketID(1<<63))},
			TransferCost: commander.Some(int64(1<<63 - 1)), TransferTime: commander.Some(int64(1<<63 - 1)),
			StorageSlot: commander.Some(i), Engineering: e,
		})
	}
	v := storedModulesView(modules...)
	// One more module, which a class cannot judge: the count of those left out.
	v.StoredModules.Modules = append(v.StoredModules.Modules, storedModule("int_madeup_size6_class5", atSol, storedPlain()))
	v.StoredModules.QuotedTo = station(long, long, 1)
	v.StoredModules.ChangesSinceList = 999999999
	v.LoginArriving = true
	v.Warnings = largestWarningsOfEveryKind()
	text, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{"limit": commander.MaxStoredRows, "class": 8, "rating": "A"})
	rows := rowsOf(t, got, "modules")
	if len(rows) != commander.MaxStoredRows {
		t.Fatalf("the answer lists %d modules, want %d", len(rows), commander.MaxStoredRows)
	}
	if rows[0]["blueprint_name"] != blueprint.Name {
		t.Fatalf("a module's blueprint_name = %v, want the longest in the table, %q", rows[0]["blueprint_name"], blueprint.Name)
	}
	for _, field := range []string{"arrives_at", "transfer_cost_cr", "station", "experimental_effect", "mount"} {
		if _, ok := rows[0][field]; !ok {
			t.Fatalf("a row lacks %s, so the answer is not the largest: %v", field, rows[0])
		}
	}
	if got["left_out_not_known"] != 1.0 {
		t.Fatalf("left_out_not_known = %v, want the one module no table holds", got["left_out_not_known"])
	}
	// The count at nine digits, as the other figures are.
	fitsBudget(t, strings.Replace(text, `"left_out_not_known":1,`, `"left_out_not_known":999999999,`, 1))
}

// storedModulesFields are the property paths stored_modules may answer with.
var storedModulesFields = append([]string{
	"list_as_of", "changes_since_list", "transfers_quoted_to", "transfers_quoted_to.system", "transfers_quoted_to.station",
	"modules", "modules[]", "modules[].name", "modules[].class", "modules[].rating", "modules[].mount", "modules[].code",
	"modules[].system", "modules[].station", "modules[].in_transit", "modules[].arrives_at",
	"modules[].transfer_cost_cr", "modules[].transfer_time_s",
	"modules[].blueprint", "modules[].blueprint_name", "modules[].grade", "modules[].grade_progress_percent",
	"modules[].experimental_effect", "modules[].engineering_not_known",
	"stored_total", "total", "left_out_not_known", "page", "next_page",
}, envelopeFields...)

// onlyListedStoredModules fills a view of stored modules with a marker in
// every text it can hold, and checks that the answer holds only
// stored_modules' fields, each marker only where its field goes, and no
// marker of what the tables or the engineering say that the answer does not
// show, nor a market id or a storage slot.
func onlyListedStoredModules(t *testing.T) {
	e := engineered("M-blueprint", 5, 0.5)
	e.Engineer, e.Effect, e.EffectName = commander.Some("M-engineer"), commander.Some("M-effectcode"), commander.Some("M-effectname")
	m := commander.StoredModule{
		Code:   "M-storedcode",
		Module: gamedataModule("M-modulecode", "M-stem", "M-modname", "M-group", "M-rating", "M-mount", "M-size"), InTable: true,
		StorageSlot: commander.Some(9101),
		Place: commander.StoredPlace{
			InTransit: true, ArrivesAt: commander.Some(arrivesAt),
			Station: commander.Station{System: commander.Some("M-system"), Name: commander.Some("M-station"), MarketID: commander.Some(commander.MarketID(9102))},
		},
		TransferCost: commander.Some(int64(9103)), TransferTime: commander.Some(int64(9104)),
		Engineering: e,
	}
	v := storedModulesView(m, m)
	v.StoredModules.QuotedTo = commander.Station{System: commander.Some("M-quotedsystem"), Name: commander.Some("M-quotedstation"), MarketID: commander.Some(commander.MarketID(9107))}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v.StoredModules), "StoredModules")

	text, got := answerTo(t, &fakeTracker{modules: v}, storedModules, map[string]any{"limit": 1})
	onlyListed(t, text, got, storedModulesFields, map[string]string{
		"M-storedcode": "modules[].code", "M-modname": "modules[].name", "M-rating": "modules[].rating", "M-mount": "modules[].mount",
		"M-system": "modules[].system", "M-station": "modules[].station",
		"M-blueprint": "modules[].blueprint", "M-effectname": "modules[].experimental_effect",
		"M-quotedsystem": "transfers_quoted_to.system", "M-quotedstation": "transfers_quoted_to.station",
	})
	for _, hidden := range []string{"M-modulecode", "M-stem", "M-group", "M-size", "M-engineer", "M-effectcode"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}
	for _, n := range []int{9101, 9102, 9107} {
		if strings.Contains(text, fmt.Sprint(n)) {
			t.Errorf("the answer holds %d, a storage slot or a market id, which no field shows", n)
		}
	}
	if got["next_page"] != 1.0 {
		t.Errorf("next_page = %v; the test no longer reaches it", got["next_page"])
	}

	// With a filter the module's code does not answer, the count of those left
	// out is given, and nothing of them.
	none := v
	none.StoredModules.Modules = []commander.StoredModule{m}
	none.StoredModules.Modules[0].Module.Rating = ""
	text, got = answerTo(t, &fakeTracker{modules: none}, storedModules, map[string]any{"rating": "A"})
	onlyListed(t, text, got, storedModulesFields, nil)
	if got["left_out_not_known"] != 1.0 || strings.Contains(text, "M-storedcode") {
		t.Errorf("left_out_not_known = %v; want 1, and nothing of the module: %s", got["left_out_not_known"], text)
	}
}

// TestStoredModulesLeftOutNotKnown checks left_out_not_known: the modules no
// filter rules out on a value the server knows and at least one filter cannot
// judge, each once, on every page, given only above 0.
func TestStoredModulesLeftOutNotKnown(t *testing.T) {
	const (
		drive, distributor = "int_hyperdrive_size5_class5", "int_powerdistributor_size4_class1"
		small, medium      = "hpt_beamlaser_fixed_small", "hpt_beamlaser_fixed_medium"
		docking, noTable   = "int_dockingcomputer_standard", "int_madeup_size6_class5"
	)
	var stored []commander.StoredModule
	for _, code := range []string{drive, distributor, small, medium, docking, noTable} {
		stored = append(stored, storedModule(code, atSol, storedPlain()))
	}
	for i, inTable := range []bool{true, true, true, true, true, false} {
		if stored[i].InTable != inTable {
			t.Fatalf("%s is in a table: %v, want %v", stored[i].Code, stored[i].InTable, inTable)
		}
	}
	for _, c := range []struct {
		name  string
		args  map[string]any
		codes []any
		count any // nil for none given
	}{
		{"rating", map[string]any{"rating": "A"}, []any{drive}, 4.0},
		{"rating_on_a_page_of_one", map[string]any{"rating": "A", "limit": 1}, []any{drive}, 4.0},
		{"rating_past_the_last_page", map[string]any{"rating": "A", "page": 7}, []any{}, 4.0},
		{"class", map[string]any{"class": 5}, []any{drive}, 2.0},
		{"class_and_rating", map[string]any{"class": 5, "rating": "A"}, []any{drive}, 2.0},
		{"two_values_not_known_count_once", map[string]any{"class": 1, "rating": "A"}, []any{}, 3.0},
		{"module_and_rating", map[string]any{"module": "beam laser", "rating": "A"}, []any{}, 3.0},
		{"module", map[string]any{"module": "frame shift drive"}, []any{drive}, 1.0},
		{"no_filter", map[string]any{}, []any{drive, distributor, small, medium, docking, noTable}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, got := answerTo(t, &fakeTracker{modules: storedModulesView(stored...)}, storedModules, c.args)
			if codes := codesOf(t, got); !reflect.DeepEqual(codes, c.codes) {
				t.Errorf("modules = %v, want %v", codes, c.codes)
			}
			if n, given := got["left_out_not_known"]; n != c.count || given != (c.count != nil) {
				t.Errorf("left_out_not_known = %v, given %v; want %v", n, given, c.count)
			}
			if got["stored_total"] != 6.0 {
				t.Errorf("stored_total = %v, want 6 whatever the filters", got["stored_total"])
			}
		})
	}
	t.Run("nothing_not_known", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{modules: storedModulesView(stored[:2]...)}, storedModules, map[string]any{"rating": "A"})
		requireAbsent(t, got, "left_out_not_known")
	})
}

// TestStoredModulesSayNothingOfHot checks that stored_modules shows no hot
// and no text of it speaks of one.
func TestStoredModulesSayNothingOfHot(t *testing.T) {
	m := storedModule("int_hyperdrive_size5_class5", atSol, storedPlain())
	text, got := answerTo(t, &fakeTracker{modules: storedModulesView(m)}, storedModules, map[string]any{})
	if _, ok := rowsOf(t, got, "modules")[0]["hot"]; ok {
		t.Errorf("a stored module shows hot: %s", text)
	}
	if strings.Contains(strings.ToLower(text), "hot") {
		t.Errorf("the answer speaks of hot: %s", text)
	}

	cs, _ := connect(t, &fakeTracker{})
	tool := listedTool(t, cs, storedModules)
	for what, v := range map[string]any{"description": tool.Description, "input schema": tool.InputSchema, "output schema": tool.OutputSchema} {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatalf("marshal %s: %v", what, err)
		}
		if strings.Contains(strings.ToLower(string(b)), "hot") {
			t.Errorf("the %s of stored_modules speaks of hot: %s", what, b)
		}
	}
}
