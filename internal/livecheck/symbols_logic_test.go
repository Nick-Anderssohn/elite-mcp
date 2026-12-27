package livecheck

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
)

// A made-up code of each kind, which no table holds.
const (
	madeUpModule     = "int_madeupmodule_size1_class1"
	madeUpPowerPlant = "int_powerplant_size9_class1"
	// madeUpDrive and madeUpBooster are of a kind the module table knows, in
	// a size no table of figures holds.
	madeUpDrive     = "int_hyperdrive_overcharge_size9_class5"
	madeUpBooster   = "int_guardianfsdbooster_size6"
	madeUpStarClass = "Q_MadeUp"
	madeUpMaterial  = "madeupmaterial"
	// madeUpEngineer is an engineer id no table holds; the check names an
	// id in base 10.
	madeUpEngineer = 900001
	// madeUpBlueprint and madeUpBlueprintID are a blueprint name and id no
	// table holds; the check names a blueprint by its id, a slash and its
	// name, or by the name alone.
	madeUpBlueprint   = "Made_Up_Blueprint"
	madeUpBlueprintID = 999001
	madeUpEffect      = "special_made_up"
	// madeUpLegalState is a legal state word the list lacks.
	madeUpLegalState = "Pardoned"
	// madeUpSignalType is a signal type word the list lacks.
	madeUpSignalType = "MadeUpSignalType"
)

// tableMaterial returns a material of a list, named by its symbol, with the
// materials table's name for it as its display name, as the game writes it.
func tableMaterial(t *testing.T, symbol string, count int) journaltest.Material {
	t.Helper()
	m, ok := gamedata.MaterialBySymbol(symbol)
	if !ok {
		t.Fatalf("%s is not in the materials table", symbol)
	}
	return journaltest.Material{Name: symbol, Count: count, DisplayName: m.Name}
}

// startJump returns a StartJump line, which names the star class the jump
// arrives at. No builder writes it, as no decoder reads it.
func startJump(at time.Time, class string) string {
	return `{ "timestamp":"` + at.UTC().Format(time.RFC3339) + `", "event":"StartJump", "JumpType":"Hyperspace", ` +
		`"StarSystem":"Sol", "SystemAddress":10000000001, "StarClass":"` + class + `" }`
}

// TestLiveSymbolsLogic checks the symbol check on folders built by hand: a
// folder whose codes are all known passes; a code planted in each place the
// check reads is reported, once, in normal form; and what it must leave out
// (a cosmetic slot, the empty slot of a swap, a power plant whose
// engineering states its capacity) is left out. A legal state word the list
// lacks is reported as the game wrote it, and a listed one, in any case, is
// not. A material whose display name in a full list is not the table's name
// is reported by its symbol, and a list whose names agree with the table's
// is not. A signal type the list lacks, or that differs from a listed one in
// case alone, is reported as the game wrote it, and a listed one, a
// carrier's among them, is not.
func TestLiveSymbolsLogic(t *testing.T) {
	at := time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC)
	header := journaltest.Fileheader{At: at}.Line()
	known := journaltest.Loadout{At: at, Modules: []journaltest.Module{
		{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5"},
		{Slot: "PowerPlant", Item: "Int_PowerPlant_Size2_Class1"},
		{Slot: "CargoHatch", Item: "modularcargobaydoor"},
		{Slot: "PaintJob", Item: "paintjob_madeup_01"}, // cosmetic: never looked up
	}}.Line()
	engineeredPlant := journaltest.Loadout{At: at, Modules: []journaltest.Module{
		{Slot: "PowerPlant", Item: madeUpPowerPlant, Engineering: &journaltest.Engineering{
			BlueprintName: "PowerPlant_Boosted", Modifiers: []journaltest.Modifier{{Label: "PowerCapacity", Value: 40, OriginalValue: 30}},
		}},
	}}.Line()

	cases := []struct {
		name    string
		lines   []string
		route   string // NavRoute.json; "" writes none
		status  string // Status.json; "" writes none
		unknown map[string][]string
		seen    map[string]int
	}{
		{
			name: "all_known",
			lines: []string{header, known, journaltest.ModuleSwap{At: at}.Line(), engineeredPlant, startJump(at, "K"),
				journaltest.Materials{At: at,
					Manufactured: []journaltest.Material{tableMaterial(t, "chemicalprocessors", 12)},
					Encoded:      []journaltest.Material{tableMaterial(t, "dataminedwake", 4)}}.Line(),
				journaltest.MaterialCollected{At: at, Name: "Iron"}.Line(),
				journaltest.EngineerProgress{At: at}.Line(), journaltest.EngineerUpdate{At: at, Rank: 4}.Line(),
				journaltest.Rank{At: at}.Line(), journaltest.Progress{At: at, Percent: journaltest.Ladders{Combat: 99}}.Line(),
				journaltest.Promotion{At: at}.Line()},
			route: journaltest.NavRoute{At: at}.Content(),
			// The hatch, the drive, the stock plant and the weapon swapped;
			// the engineered plant is a module too, which the rules know.
			// The list's four materials, iron among them in two spellings.
			// The list's three engineers, one of them also on the plant's
			// engineering and on the single line.
			// The engineered plant's blueprint, by its name; no effect.
			// The rank list's eight ladders at 0, and the promotion to
			// combat 1; the percentage is no rank.
			// The display names of the list's two materials that carry
			// one; the raw list carries none.
			seen: map[string]int{tableMaterials: 4, tableModules: 5, tablePowerPlants: 1, tableDrives: 1, tableBoosters: 0, tableStarClasses: 3, tableEngineers: 3,
				tableBlueprints: 1, tableEffects: 0, tableRanks: 9, tableMaterialNames: 2},
		},
		{
			name: "material_of_each_material_line",
			lines: []string{
				header,
				journaltest.Materials{At: at, Raw: []journaltest.Material{{Name: madeUpMaterial, Count: 1}},
					Manufactured: []journaltest.Material{{Name: madeUpMaterial + "_a", Count: 1}},
					Encoded:      []journaltest.Material{{Name: "$" + madeUpMaterial + "_b_name;", Count: 1}}}.Line(),
				journaltest.MaterialCollected{At: at, Name: madeUpMaterial + "_c"}.Line(),
				journaltest.MaterialDiscarded{At: at, Name: madeUpMaterial + "_d"}.Line(),
				journaltest.MaterialTrade{At: at, Paid: journaltest.TradeSide{Material: madeUpMaterial + "_e", Quantity: 6},
					Received: journaltest.TradeSide{Material: madeUpMaterial + "_f", Quantity: 1}}.Line(),
				journaltest.EngineerCraft{At: at, Ingredients: []journaltest.Material{{Name: madeUpMaterial + "_g", Count: 1}}}.Line(),
				journaltest.EngineerContribution{At: at, Material: madeUpMaterial + "_h"}.Line(),
				journaltest.Synthesis{At: at, Materials: []journaltest.Material{{Name: madeUpMaterial + "_i", Count: 1}}}.Line(),
				journaltest.TechnologyBroker{At: at, Materials: []journaltest.Material{{Name: madeUpMaterial + "_j", Count: 1}}}.Line(),
				journaltest.ScientificResearch{At: at, Name: madeUpMaterial + "_k"}.Line(),
				journaltest.MissionCompleted{At: at, MaterialsReward: []journaltest.Material{{Name: madeUpMaterial + "_l", Count: 1}}}.Line(),
			},
			unknown: map[string][]string{tableMaterials: {
				madeUpMaterial, madeUpMaterial + "_a", madeUpMaterial + "_b", madeUpMaterial + "_c", madeUpMaterial + "_d", madeUpMaterial + "_e",
				madeUpMaterial + "_f", madeUpMaterial + "_g", madeUpMaterial + "_h", madeUpMaterial + "_i", madeUpMaterial + "_j",
				madeUpMaterial + "_k", madeUpMaterial + "_l",
			}},
		},
		{
			name: "engineer_of_each_line",
			lines: []string{
				header,
				journaltest.EngineerProgress{At: at, Engineers: []journaltest.EngineerEntry{
					{Engineer: "Felicity Farseer", EngineerID: journaltest.DefaultEngineerID, Progress: "Known"},
					{Engineer: "Made Up", EngineerID: madeUpEngineer, Progress: "Known"},
				}}.Line(),
				journaltest.EngineerUpdate{At: at, Engineer: "Made Up", EngineerID: madeUpEngineer + 1, Rank: 1}.Line(),
				journaltest.EngineerCraft{At: at, Engineering: journaltest.Engineering{Engineer: "Made Up", EngineerID: madeUpEngineer + 2}}.Line(),
				journaltest.Loadout{At: at, Modules: []journaltest.Module{
					{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &journaltest.Engineering{Engineer: "Made Up", EngineerID: madeUpEngineer + 3}},
					{Slot: "PowerPlant", Item: "int_powerplant_size2_class1"},
				}}.Line(),
			},
			unknown: map[string][]string{tableEngineers: {"900001", "900002", "900003", "900004"}},
			seen:    map[string]int{tableEngineers: 5},
		},
		{
			name: "blueprint_of_a_roll_and_a_loadout",
			lines: []string{
				header,
				// Known by its id.
				journaltest.EngineerCraft{At: at, Engineering: journaltest.Engineering{BlueprintID: journaltest.FSDLongRangeGrade5}}.Line(),
				// Known by its name, as the id is not in the table.
				journaltest.EngineerCraft{At: at, Engineering: journaltest.Engineering{BlueprintID: madeUpBlueprintID}}.Line(),
				// Neither known: by its name alone, and by its id and name.
				journaltest.EngineerCraft{At: at, Engineering: journaltest.Engineering{BlueprintName: madeUpBlueprint}}.Line(),
				journaltest.Loadout{At: at, Modules: []journaltest.Module{
					{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &journaltest.Engineering{BlueprintID: madeUpBlueprintID + 1, BlueprintName: madeUpBlueprint}},
					{Slot: "PowerPlant", Item: "int_powerplant_size2_class1"},
				}}.Line(),
			},
			unknown: map[string][]string{tableBlueprints: {"999002/made_up_blueprint", "made_up_blueprint"}},
			seen:    map[string]int{tableBlueprints: 4},
		},
		{
			name: "experimental_effect_of_a_roll_and_a_loadout",
			lines: []string{
				header,
				journaltest.EngineerCraft{At: at, ApplyExperimentalEffect: madeUpEffect + "_a",
					Engineering: journaltest.Engineering{ExperimentalEffect: madeUpEffect + "_b"}}.Line(),
				journaltest.EngineerCraft{At: at, ApplyExperimentalEffect: "special_fsd_heavy",
					Engineering: journaltest.Engineering{ExperimentalEffect: "Special_FSD_Heavy"}}.Line(),
				journaltest.Loadout{At: at, Modules: []journaltest.Module{
					{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Engineering: &journaltest.Engineering{ExperimentalEffect: madeUpEffect + "_c"}},
				}}.Line(),
			},
			unknown: map[string][]string{tableEffects: {madeUpEffect + "_a", madeUpEffect + "_b", madeUpEffect + "_c"}},
			seen:    map[string]int{tableEffects: 4, tableBlueprints: 1},
		},
		{
			name: "rank_of_a_list_and_a_promotion",
			lines: []string{
				header,
				journaltest.Rank{At: at, Ranks: journaltest.Ladders{Combat: 14, Empire: 14}}.Line(),
				journaltest.Progress{At: at, Percent: journaltest.Ladders{Trade: 200}}.Line(),
				journaltest.Promotion{At: at, Ladder: "Empire", Rank: 15}.Line(),
				journaltest.Promotion{At: at, Ladder: "Soldier", Rank: 3}.Line(),
			},
			// The list's eight, combat 14 above its top; empire 15 of the
			// promotion; mercenary 3 is known. Progress is never looked up.
			unknown: map[string][]string{tableRanks: {"combat/14", "empire/15"}},
			seen:    map[string]int{tableRanks: 10},
		},
		{
			name: "module_in_a_loadout",
			lines: []string{header, journaltest.Loadout{At: at, Modules: []journaltest.Module{
				{Slot: "Slot01_Size2", Item: madeUpModule},
			}}.Line()},
			unknown: map[string][]string{tableModules: {madeUpModule}},
		},
		{
			name: "module_of_each_module_line",
			lines: []string{
				header,
				journaltest.EngineerCraft{At: at, Module: madeUpModule}.Line(),
				journaltest.ModuleBuy{At: at, BuyItem: madeUpModule + "_a", SellItem: madeUpModule + "_b", StoredItem: madeUpModule + "_c"}.Line(),
				journaltest.ModuleSell{At: at, SellItem: madeUpModule + "_d"}.Line(),
				journaltest.ModuleSwap{At: at, FromItem: madeUpModule + "_e", ToItem: madeUpModule + "_f"}.Line(),
				journaltest.ModuleStore{At: at, StoredItem: madeUpModule + "_g", ReplacementItem: madeUpModule + "_h"}.Line(),
				journaltest.MassModuleStore{At: at, Items: []journaltest.StoredModule{{Slot: "Slot01_Size2", Name: madeUpModule + "_i"}}}.Line(),
				journaltest.ModuleRetrieve{At: at, RetrievedItem: madeUpModule + "_j", SwapOutItem: madeUpModule + "_k"}.Line(),
			},
			unknown: map[string][]string{tableModules: {
				madeUpModule, madeUpModule + "_a", madeUpModule + "_b", madeUpModule + "_c", madeUpModule + "_d", madeUpModule + "_e",
				madeUpModule + "_f", madeUpModule + "_g", madeUpModule + "_h", madeUpModule + "_i", madeUpModule + "_j", madeUpModule + "_k",
			}},
		},
		{
			name: "module_in_storage",
			lines: []string{
				header,
				journaltest.StoredModules{At: at, Items: []journaltest.ListedModule{
					{Name: madeUpModule + "_l", StorageSlot: 1},
					{Name: madeUpModule + "_m", StorageSlot: 2, InTransit: true},
				}}.Line(),
				journaltest.ModuleSellRemote{At: at, StorageSlot: 3, SellItem: madeUpModule + "_n"}.Line(),
				journaltest.FetchRemoteModule{At: at, StorageSlot: 4, StoredItem: madeUpModule + "_o"}.Line(),
				journaltest.ModuleBuyAndStore{At: at, BuyItem: madeUpModule + "_p"}.Line(),
			},
			unknown: map[string][]string{tableModules: {
				madeUpModule + "_l", madeUpModule + "_m", madeUpModule + "_n", madeUpModule + "_o", madeUpModule + "_p",
			}},
		},
		{
			name: "cosmetic_slot_is_not_looked_up",
			lines: []string{header,
				journaltest.ModuleBuy{At: at, Slot: "Decal1", BuyItem: madeUpModule}.Line(),
				journaltest.Loadout{At: at, Modules: []journaltest.Module{{Slot: "ShipKitSpoiler", Item: madeUpModule}}}.Line(),
			},
			seen: map[string]int{tableModules: 0},
		},
		{
			name: "stock_power_plant",
			lines: []string{header, journaltest.Loadout{At: at, Modules: []journaltest.Module{
				{Slot: "PowerPlant", Item: madeUpPowerPlant},
			}}.Line()},
			unknown: map[string][]string{tablePowerPlants: {madeUpPowerPlant}},
		},
		{
			// A drive and a booster the tables of figures lack are each
			// named, engineered or not, once whatever the form of the code;
			// the module table knows their kind, so the modules list passes.
			name: "drive_and_booster_the_tables_lack",
			lines: []string{header,
				journaltest.Loadout{At: at, Modules: []journaltest.Module{
					{Slot: "FrameShiftDrive", Item: "Int_Hyperdrive_Overcharge_Size9_Class5", Engineering: &journaltest.Engineering{}},
					{Slot: "Slot01_Size6", Item: madeUpBooster},
				}}.Line(),
				journaltest.Loadout{At: at.Add(time.Second), Modules: []journaltest.Module{{Slot: "FrameShiftDrive", Item: madeUpDrive}}}.Line(),
			},
			unknown: map[string][]string{tableDrives: {madeUpDrive}, tableBoosters: {madeUpBooster}},
			seen:    map[string]int{tableDrives: 1, tableBoosters: 1, tableModules: 2},
		},
		{
			// The same kinds in a size the tables hold, and the one drive with
			// a second code.
			name: "drives_and_booster_the_tables_hold",
			lines: []string{header,
				journaltest.Loadout{At: at, Modules: []journaltest.Module{
					{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size2_class1_free"},
					{Slot: "Slot01_Size5", Item: "int_guardianfsdbooster_size5"},
				}}.Line(),
				known,
			},
			seen: map[string]int{tableDrives: 2, tableBoosters: 1},
		},
		{
			name:    "legal_state_not_listed",
			lines:   []string{header},
			status:  journaltest.Status{At: at, LegalState: madeUpLegalState}.Line(),
			unknown: map[string][]string{tableLegal: {madeUpLegalState}},
			seen:    map[string]int{tableLegal: 1},
		},
		{
			name:   "legal_state_listed",
			lines:  []string{header},
			status: journaltest.Status{At: at, LegalState: "allied"}.Line(),
			seen:   map[string]int{tableLegal: 1},
		},
		{
			// An empty word is no legal state: the server holds none.
			name:   "legal_state_empty",
			lines:  []string{header},
			status: journaltest.Status{At: at, LegalState: journaltest.Empty}.Line(),
			seen:   map[string]int{tableLegal: 0},
		},
		{
			// A type the list lacks, and a listed one written in another
			// case, are each reported once, as written: the server compares
			// a type as written. A carrier's name is never read.
			name: "signal_type_not_listed",
			lines: []string{header,
				journaltest.FSSSignalDiscovered{At: at, SignalType: madeUpSignalType, SignalName: "Made Up Name"}.Line(),
				journaltest.FSSSignalDiscovered{At: at.Add(time.Second), SignalType: madeUpSignalType}.Line(),
				journaltest.FSSSignalDiscovered{At: at, SignalType: "combat", SignalName: "Made Up Conflict Zone"}.Line(),
				journaltest.FSSSignalDiscovered{At: at, SignalType: "Combat", SignalName: "Made Up Conflict Zone"}.Line(),
			},
			unknown: map[string][]string{tableSignalTypes: {madeUpSignalType, "combat"}},
			seen:    map[string]int{tableSignalTypes: 3},
		},
		{
			// Every listed type passes, the two carrier types among them; a
			// line with no type, or an empty one, is not seen.
			name: "signal_types_listed",
			lines: []string{header,
				journaltest.FSSSignalDiscovered{At: at, SignalType: "StationCoriolis", SignalName: "Made Up Station"}.Line(),
				journaltest.FSSSignalDiscovered{At: at, SignalType: "USS", SignalName: "$USS_Distress;",
					SignalNameLocalised: "Unidentified signal source", TimeRemaining: 600}.Line(),
				journaltest.FSSSignalDiscovered{At: at, SignalType: journaltest.FleetCarrierSignal, SignalName: journaltest.MadeUpFleetCarrier, IsStation: true}.Line(),
				journaltest.FSSSignalDiscovered{At: at, SignalType: journaltest.SquadronCarrierSignal, SignalName: journaltest.MadeUpSquadronCarrier}.Line(),
				journaltest.FSSSignalDiscovered{At: at, Omit: []string{"SignalType"}}.Line(),
				journaltest.FSSSignalDiscovered{At: at, SignalType: journaltest.Empty}.Line(),
			},
			seen: map[string]int{tableSignalTypes: 4},
		},
		{
			// A display name that differs from the table's, by an "s" or by
			// case, is reported by the material's symbol, once, even when
			// another list gives the table's name. A material the table
			// lacks is the materials list's to report, not this one's, and
			// a display name of a line that is not a full list is not read.
			name: "material_name_differs",
			lines: []string{
				header,
				journaltest.Materials{At: at,
					Manufactured: []journaltest.Material{tableMaterial(t, "chemicalprocessors", 12),
						{Name: madeUpMaterial, Count: 1, DisplayName: "Made Up Name"}},
					Encoded: []journaltest.Material{{Name: "compactemissionsdata", Count: 5, DisplayName: "Abnormal Compact Emission Data"},
						tableMaterial(t, "dataminedwake", 4)}}.Line(),
				journaltest.Materials{At: at.Add(time.Hour),
					Manufactured: []journaltest.Material{{Name: "chemicalprocessors", Count: 12, DisplayName: "chemical processors"}},
					Encoded:      []journaltest.Material{tableMaterial(t, "compactemissionsdata", 5)}}.Line(),
				journaltest.MaterialCollected{At: at, Name: "iron"}.Line(),
			},
			unknown: map[string][]string{tableMaterials: {madeUpMaterial}, tableMaterialNames: {"chemicalprocessors", "compactemissionsdata"}},
			seen:    map[string]int{tableMaterialNames: 3},
		},
		{
			// Every display name the game wrote is the table's name, in
			// every list, whatever the form of the symbol; a material
			// written with no display name is not seen.
			name: "material_names_agree",
			lines: []string{
				header,
				journaltest.Materials{At: at,
					Raw:          []journaltest.Material{{Name: "iron", Count: 10}},
					Manufactured: []journaltest.Material{tableMaterial(t, "chemicalprocessors", 12)},
					Encoded: []journaltest.Material{tableMaterial(t, "compactemissionsdata", 5),
						{Name: "$dataminedwake_name;", Count: 4, DisplayName: "Datamined Wake Exceptions"}}}.Line(),
				journaltest.Materials{At: at.Add(time.Hour), Manufactured: []journaltest.Material{},
					Encoded: []journaltest.Material{tableMaterial(t, "compactemissionsdata", 6)}}.Line(),
			},
			seen: map[string]int{tableMaterialNames: 3},
		},
		{
			name:    "star_class_of_a_journal_line",
			lines:   []string{header, startJump(at, madeUpStarClass), startJump(at, "q_madeup")},
			unknown: map[string][]string{tableStarClasses: {"q_madeup"}},
		},
		{
			name:  "star_class_of_the_route",
			lines: []string{header},
			route: journaltest.NavRoute{At: at, Route: []journaltest.RouteStop{
				{StarSystem: "Sol", SystemAddress: 1, StarClass: "G"},
				{StarSystem: "Alpha Centauri", SystemAddress: 2, StarClass: madeUpStarClass},
			}}.Content(),
			unknown: map[string][]string{tableStarClasses: {"q_madeup"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := journaltest.New(t)
			f.Journal(journaltest.Name(at, 1), tc.lines...)
			if tc.route != "" {
				f.WriteSide(journaltest.NavRouteFile, tc.route)
			}
			if tc.status != "" {
				f.WriteSide(journaltest.StatusFile, tc.status)
			}
			r, err := checkSymbols(t.Context(), f.Dir())
			if err != nil {
				t.Fatal(err)
			}
			if r.Unreadable != 0 || r.Dropped != 0 {
				t.Errorf("unreadable=%d dropped=%d, want 0 and 0", r.Unreadable, r.Dropped)
			}
			for _, table := range symbolTables {
				c, ok := r.Tables[table]
				if !ok || c.Table != table {
					t.Fatalf("no count for the %s table: %+v", table, r.Tables)
				}
				if !slices.Equal(c.Unknown, tc.unknown[table]) {
					t.Errorf("%s: unknown %v, want %v", table, c.Unknown, tc.unknown[table])
				}
				if want, ok := tc.seen[table]; ok && c.Seen != want {
					t.Errorf("%s: seen %d, want %d", table, c.Seen, want)
				}
			}
		})
	}

	t.Run("display_texts", func(t *testing.T) {
		r := symbolsOf(t, append([]string{header}, twinLines(at, "Made Up Text")...))
		want := displayTextCount{StationRaw: 3, StationGiven: 3, MissionRaw: 3, MissionGiven: 3, StakeRaw: 6, StakeGiven: 6, ValueRaw: 2, ValueGiven: 2}
		if r.DisplayTexts != want {
			t.Errorf("display texts = %+v, want %+v: each twin at each of its places, counted raw and given", r.DisplayTexts, want)
		}
	})
	t.Run("display_texts_that_hold_no_text", func(t *testing.T) {
		for _, twin := range []any{"", "   ", 7, true, map[string]any{"Text": "Made Up"}, json.RawMessage("null")} {
			r := symbolsOf(t, append([]string{header}, twinLines(at, twin)...))
			if r.DisplayTexts != (displayTextCount{}) {
				t.Errorf("display texts with twins that are %v = %+v, want none counted", twin, r.DisplayTexts)
			}
		}
	})
	t.Run("display_texts_not_given", func(t *testing.T) {
		// The events of lines with no twin, beside the raw bytes of the same
		// lines with their twins: a reader that gave no display text.
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), append([]string{header}, twinLines(at, nil)...)...)
		batches, err := readFolder(t.Context(), f.Dir())
		if err != nil {
			t.Fatal(err)
		}
		var c displayTextCount
		for _, b := range batches {
			for _, e := range b.Events {
				givenDisplayTexts(e, &c)
			}
		}
		rawDisplayTexts([]byte(strings.Join(twinLines(at, "Made Up Text"), "\r\n")+"\r\n"), &c)
		want := displayTextCount{StationRaw: 3, MissionRaw: 3, StakeRaw: 6, ValueRaw: 2}
		if c != want {
			t.Errorf("display texts not given = %+v, want %+v", c, want)
		}
	})
	t.Run("display_texts_line", func(t *testing.T) {
		c := displayTextCount{StationRaw: 1, StationGiven: 2, MissionRaw: 3, MissionGiven: 4, StakeRaw: 5, StakeGiven: 6, ValueRaw: 7, ValueGiven: 8}
		want := "live symbols display_texts: station_raw=1 station_given=2 mission_raw=3 mission_given=4 " +
			"stake_raw=5 stake_given=6 value_raw=7 value_given=8"
		if got := c.String(); got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})

	t.Run("every_table_is_checked", func(t *testing.T) {
		want := []string{tableMaterials, tableModules, tablePowerPlants, tableDrives, tableBoosters, tableStarClasses, tableEngineers, tableBlueprints, tableEffects, tableRanks, tableLegal, tableMaterialNames, tableSignalTypes}
		if !slices.Equal(symbolTables, want) {
			t.Errorf("symbolTables = %q, want %q", symbolTables, want)
		}
	})
	t.Run("line", func(t *testing.T) {
		c := symbolCount{Table: tableModules, Seen: 212, Unknown: []string{madeUpModule}}
		if got, want := c.String(), "live symbols modules: seen=212 unknown=1"; got != want {
			t.Errorf("String = %q, want %q", got, want)
		}
	})
}

// symbolsOf runs the symbol check over a folder of one journal file of the
// lines given, and fails the test when a file is unreadable or a line is
// dropped.
func symbolsOf(t *testing.T, lines []string) symbolReading {
	t.Helper()
	f := journaltest.New(t)
	f.Journal(journaltest.Name(time.Date(2026, 12, 1, 12, 0, 0, 0, time.UTC), 1), lines...)
	r, err := checkSymbols(t.Context(), f.Dir())
	if err != nil {
		t.Fatal(err)
	}
	if r.Unreadable != 0 || r.Dropped != 0 {
		t.Fatalf("unreadable=%d dropped=%d, want 0 and 0", r.Unreadable, r.Dropped)
	}
	return r
}

// twinLines are lines that hold each of the four twins at each of its
// places, with the twin given (nil writes none): a station's name on Docked,
// Undocked and Location; a mission's name in each list of Missions; both
// stakes of a conflict on Location, FSDJump and CarrierJump; and a modified
// value given as text on a Loadout module and on EngineerCraft. Every symbol
// and text is made up.
func twinLines(at time.Time, twin any) []string {
	conflicts := []journaltest.Conflict{{
		Faction1: journaltest.ConflictSide{Name: "Made Up Faction", Stake: "$MADE_UP_Stake;", StakeLocalised: twin},
		Faction2: journaltest.ConflictSide{Name: "Another Made Up Faction", Stake: "$MADE_UP_Stake;", StakeLocalised: twin},
	}}
	politics := journaltest.Politics{Conflicts: conflicts}
	listed := []journaltest.ListedMission{{MissionID: 1, NameLocalised: twin, Expires: 600}}
	modifier := journaltest.Modifier{Label: "WeaponMode", ValueStr: "$MADE_UP_Mode;", ValueStrLocalised: twin}
	if twin == nil {
		modifier.Omit = []string{"ValueStr_Localised"}
	}
	modifiers := []journaltest.Modifier{{Label: "Mass", Value: 26, OriginalValue: 20}, modifier}
	const station = "$MADE_UP_Station:#index=1;"
	return []string{
		journaltest.Location{At: at, Docked: true, StationName: station, StationNameLocalised: twin, Politics: politics}.Line(),
		journaltest.Docked{At: at, StationName: station, StationNameLocalised: twin}.Line(),
		journaltest.Undocked{At: at, StationName: station, StationNameLocalised: twin}.Line(),
		journaltest.FSDJump{At: at, Politics: politics}.Line(),
		journaltest.CarrierJump{At: at, Politics: politics}.Line(),
		journaltest.Missions{At: at, Active: listed, Failed: listed, Complete: listed}.Line(),
		journaltest.Loadout{At: at, Modules: []journaltest.Module{{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5",
			Engineering: &journaltest.Engineering{Modifiers: modifiers}}}}.Line(),
		journaltest.EngineerCraft{At: at, Engineering: journaltest.Engineering{Modifiers: modifiers}}.Line(),
	}
}
