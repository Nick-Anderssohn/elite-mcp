package app

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestAnotherShipThroughTheReader checks, end to end through the real
// reader and on both protocol paths, a ship named by its id. In an older
// file the commander logs in aboard a Cobra, swaps into an Asp Explorer,
// which stores the Cobra, and the game writes the Asp Explorer's loadout,
// with a drive at grade 3 and a rebuy cost; a roll takes the drive to grade
// 4, one roll of four done; the game lists the stored ships, a Python and
// the Cobra here and a Type-6 at another station; and the commander swaps
// into the Python, which stores the Asp Explorer. In the newest file the
// commander logs in aboard the Python, with the materials and the engineers,
// sells the Cobra, and opens the modules panel. So the Asp Explorer is in
// storage with a loadout only the older file holds, the Type-6 has no
// loadout line, and the Cobra was sold, though its loadout is held.
func TestAnotherShipThroughTheReader(t *testing.T) {
	older := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	newest := older.AddDate(0, 0, 10)
	askedAt := newest.Add(10 * time.Minute)

	// The made-up ships of the folder and their figures.
	const (
		soldCobra    = 31
		storedAsp    = 32
		flownPython  = 33
		remoteType6  = 34
		unknownShip  = 99
		aspName      = "Made Up Stowaway"
		aspIdent     = "TP-32"
		aspRebuy     = 1765000
		pythonRebuy  = 2860000
		aspPlant     = "int_powerplant_size5_class2"
		aspCapacity  = 15.3
		pythonPlant  = "int_powerplant_size7_class2"
		drive        = "int_hyperdrive_size5_class5"
		felicity     = "Felicity Farseer"
		felicityID   = 300100
		grade3ID     = 128673692
		wakeEchoes   = "disruptedwakeechoes"
		fsdTelemetry = "fsdtelemetry"
	)
	aspLoadoutAt := older.Add(2 * time.Minute)
	rolledAt := older.Add(5 * time.Minute)

	grade3 := journaltest.Engineering{Engineer: felicity, EngineerID: felicityID, BlueprintID: grade3ID, BlueprintName: "FSD_LongRange", Level: 3, Quality: 1}
	grade4 := grade3
	grade4.BlueprintID, grade4.Level, grade4.Quality = journaltest.FSDLongRangeGrade4, 4, 0.25
	aspModules := []journaltest.Module{
		{Slot: "PowerPlant", Item: aspPlant, Priority: 1},
		{Slot: "FrameShiftDrive", Item: drive, Engineering: &grade3},
	}
	pythonModules := []journaltest.Module{
		{Slot: "PowerPlant", Item: pythonPlant, Priority: 1},
		{Slot: "FrameShiftDrive", Item: drive},
	}
	pythonLoadout := func(at time.Time) string {
		return journaltest.Loadout{At: at, Ship: "python", ShipID: flownPython, ShipName: "Made Up Flagship", ShipIdent: "TP-33",
			Rebuy: pythonRebuy, Modules: pythonModules}.Line()
	}

	f := journaltest.New(t)
	f.Journal(journaltest.Name(older, 1),
		journaltest.Fileheader{At: older}.Line(),
		journaltest.Commander{At: older.Add(5 * time.Second)}.Line(),
		journaltest.LoadGame{At: older.Add(5 * time.Second), Ship: "CobraMkIII", ShipLocalised: "Cobra Mk III", ShipID: soldCobra}.Line(),
		journaltest.Location{At: older.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: older.Add(15 * time.Second)}.Line(),
		journaltest.Loadout{At: older.Add(16 * time.Second), Ship: "cobramkiii", ShipID: soldCobra, Rebuy: 40000}.Line(),
		journaltest.ShipyardSwap{At: older.Add(time.Minute), ShipType: "asp", ShipTypeLocalised: "Asp Explorer", ShipID: storedAsp,
			OldShip: "CobraMkIII", OldShipID: soldCobra}.Line(),
		journaltest.Loadout{At: aspLoadoutAt, Ship: "asp", ShipID: storedAsp, ShipName: aspName, ShipIdent: aspIdent,
			Rebuy: aspRebuy, Modules: aspModules}.Line(),
		journaltest.EngineerCraft{At: rolledAt, Slot: "FrameShiftDrive", Module: drive, Engineering: grade4}.Line(),
		journaltest.StoredShips{
			At: older.Add(10 * time.Minute),
			ShipsHere: []journaltest.ListedShip{
				{ShipID: flownPython, ShipType: "python", ShipTypeLocalised: "Python", Value: 56000000},
				{ShipID: soldCobra, ShipType: "cobramkiii", ShipTypeLocalised: "Cobra Mk III", Value: 300000},
			},
			ShipsRemote: []journaltest.ListedShip{{ShipID: remoteType6, ShipType: "type6", ShipTypeLocalised: "Type-6 Transporter", Value: 1000000}},
		}.Line(),
		journaltest.ShipyardSwap{At: older.Add(12 * time.Minute), ShipType: "python", ShipTypeLocalised: "Python", ShipID: flownPython,
			OldShip: "Asp", OldShipID: storedAsp}.Line(),
		pythonLoadout(older.Add(12*time.Minute+2*time.Second)),
		journaltest.Shutdown{At: older.Add(20 * time.Minute)}.Line(),
	)
	f.Journal(journaltest.Name(newest, 1),
		journaltest.Fileheader{At: newest}.Line(),
		journaltest.Commander{At: newest.Add(5 * time.Second)}.Line(),
		journaltest.Materials{
			At:           newest.Add(5 * time.Second),
			Raw:          []journaltest.Material{{Name: "arsenic", Count: 4}},
			Manufactured: []journaltest.Material{{Name: "chemicalprocessors", Count: 12}},
			Encoded:      []journaltest.Material{{Name: wakeEchoes, Count: 30}},
		}.Line(),
		journaltest.LoadGame{At: newest.Add(5 * time.Second), Ship: "Python", ShipLocalised: "Python", ShipID: flownPython}.Line(),
		journaltest.EngineerProgress{At: newest.Add(6 * time.Second), Engineers: []journaltest.EngineerEntry{
			{Engineer: felicity, EngineerID: felicityID, Progress: "Unlocked", Rank: 5},
		}}.Line(),
		journaltest.Location{At: newest.Add(10 * time.Second), Docked: true}.Line(),
		journaltest.Missions{At: newest.Add(15 * time.Second)}.Line(),
		pythonLoadout(newest.Add(16*time.Second)),
		journaltest.ShipyardSell{At: newest.Add(time.Minute), ShipType: "cobramkiii", SellShipID: soldCobra}.Line(),
	)
	f.WriteSide(journaltest.ModulesInfoFile, journaltest.ModulesInfo{At: newest.Add(2 * time.Minute), Modules: []journaltest.ModuleDraw{
		{Slot: "PowerPlant", Item: pythonPlant, Power: 0, Priority: 1},
		{Slot: "FrameShiftDrive", Item: drive, Power: 0.5},
	}}.Content())

	// session returns a new server on the folder, at askedAt, on path p.
	session := func(t *testing.T, p mcptest.Path) func(tool string, args map[string]any) map[string]any {
		t.Helper()
		cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
		return func(tool string, args map[string]any) map[string]any {
			t.Helper()
			_, got := mcptest.Answer(t, callTool(t, cs, tool, args))
			return got
		}
	}
	refusal := func(t *testing.T, p mcptest.Path, tool string, args map[string]any) string {
		t.Helper()
		cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
		return errorText(t, callTool(t, cs, tool, args))
	}
	byID := func(id int) map[string]any { return map[string]any{"ship_id": id} }
	rangeEntry := func() []any {
		return []any{map[string]any{"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drive"}}
	}
	planFor := func(id any) map[string]any {
		args := map[string]any{"entries": rangeEntry()}
		if id != nil {
			args["ship_id"] = id
		}
		return args
	}
	// need returns a plan's need of a material, and whether it needs any.
	need := func(got map[string]any, symbol string) (float64, bool) {
		rows, _ := got["materials"].([]any)
		for _, r := range rows {
			if row, _ := r.(map[string]any); row["symbol"] == symbol {
				n, _ := row["need"].(float64)
				return n, true
			}
		}
		return 0, false
	}
	// firstEntry returns the first entry of a plan.
	firstEntry := func(t *testing.T, got map[string]any) map[string]any {
		t.Helper()
		entries, _ := got["entries"].([]any)
		if len(entries) == 0 {
			t.Fatalf("the plan has no entry: %v", got)
		}
		entry, _ := entries[0].(map[string]any)
		return entry
	}
	// checkStoredShip checks the ship of an answer about a stored ship.
	checkStoredShip := func(t *testing.T, got map[string]any, id int, typ string) {
		t.Helper()
		ship, _ := got["ship"].(map[string]any)
		if ship["id"] != float64(id) || ship["type"] != typ {
			t.Errorf("ship = %v, want the %s of id %d", got["ship"], typ, id)
		}
		if got["ship_in_storage"] != true {
			t.Errorf("ship_in_storage = %#v, want true", got["ship_in_storage"])
		}
	}
	// checkNoDraw checks that an answer about a stored ship gives no draw,
	// no module's figure and no warning of the power file, and lists the
	// draw in not_known.
	checkNoDraw := func(t *testing.T, got map[string]any) {
		t.Helper()
		if power, _ := got["power"].(map[string]any); power != nil {
			for _, key := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
				if v, ok := power[key]; ok {
					t.Errorf("power.%s = %#v, want none for a ship in storage", key, v)
				}
			}
		}
		rows, _ := got["modules"].([]any)
		for _, r := range rows {
			if row, _ := r.(map[string]any); row["power_mw"] != nil {
				t.Errorf("the row of %v has a power_mw", row["slot"])
			}
		}
		if notKnownEntry(got, "power.draw_mw") == nil {
			t.Errorf("not_known %v does not list power.draw_mw", got["not_known"])
		}
		if anyWarningHolds(got, "ModulesInfo.json") {
			t.Errorf("warnings %v speak of the power file", got["warnings"])
		}
	}

	t.Run("a_stored_ship_from_an_older_file", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got := session(t, p)("ship_loadout", byID(storedAsp))
			checkStoredShip(t, got, storedAsp, "Asp Explorer")
			if ship, _ := got["ship"].(map[string]any); ship["name"] != aspName || ship["ident"] != aspIdent {
				t.Errorf("ship = %v, want the name and ident of its loadout line", got["ship"])
			}
			fsd := moduleRowsBySlot(t, got)["FrameShiftDrive"]
			if fsd["blueprint"] != "FSD_LongRange" || fsd["grade"] != 4.0 || fsd["grade_progress_percent"] != 25.0 {
				t.Errorf("the drive's row is %v, want FSD_LongRange at grade 4, 25 percent through: the roll after its loadout line", fsd)
			}
			for key, want := range map[string]any{
				"loadout_as_of":      aspLoadoutAt.Format(time.RFC3339),
				"modules_changed_at": rolledAt.Format(time.RFC3339),
				"rebuy_cost_cr":      float64(aspRebuy),
			} {
				if got[key] != want {
					t.Errorf("%s = %#v, want %#v", key, got[key], want)
				}
			}
			if power, _ := got["power"].(map[string]any); power["capacity_mw"] != aspCapacity || power["capacity_source"] != "table" {
				t.Errorf("power = %v, want the table's capacity of its plant", got["power"])
			}
			checkNoDraw(t, got)
		})
	})

	t.Run("the_ship_flown_by_its_id", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			ask := session(t, p)
			byItsID, flown := ask("ship_loadout", byID(flownPython)), ask("ship_loadout", map[string]any{})
			if !reflect.DeepEqual(byItsID, flown) {
				t.Errorf("by its id the ship flown's answer is\n%v\nwithout ship_id\n%v", byItsID, flown)
			}
			if power, _ := flown["power"].(map[string]any); power["draw_mw"] == nil {
				t.Errorf("power = %v, want the ship flown's draw", flown["power"])
			}
			if _, ok := byItsID["ship_in_storage"]; ok {
				t.Errorf("the ship flown has ship_in_storage %v", byItsID["ship_in_storage"])
			}
			plan, flownPlan := ask("engineering_plan", planFor(flownPython)), ask("engineering_plan", planFor(nil))
			if !reflect.DeepEqual(firstEntry(t, plan), firstEntry(t, flownPlan)) || plan["rolls_total"] != flownPlan["rolls_total"] {
				t.Errorf("by its id the ship flown's plan is %v, without ship_id %v", plan["entries"], flownPlan["entries"])
			}
		})
	})

	t.Run("asked_first_and_after_other_questions", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			first := session(t, p)("ship_loadout", byID(storedAsp))
			firstPlan := session(t, p)("engineering_plan", planFor(storedAsp))
			// Asked after the questions that read less of the journals.
			ask := session(t, p)
			flown := ask("ship_loadout", map[string]any{})
			ships := ask("stored_ships", map[string]any{})
			ask("materials", map[string]any{})
			ask("engineering_plan", planFor(nil))
			if after := ask("ship_loadout", byID(storedAsp)); !reflect.DeepEqual(after, first) {
				t.Errorf("asked after other questions, the answer is\n%v\nasked first\n%v", after, first)
			}
			if after := ask("engineering_plan", planFor(storedAsp)); !reflect.DeepEqual(after, firstPlan) {
				t.Errorf("asked after other questions, the plan is\n%v\nasked first\n%v", after, firstPlan)
			}
			// Asking it changes no other answer.
			if again := ask("ship_loadout", map[string]any{}); !reflect.DeepEqual(again, flown) {
				t.Errorf("after the question by id, the ship flown's answer is\n%v\nbefore it\n%v", again, flown)
			}
			if again := ask("stored_ships", map[string]any{}); !reflect.DeepEqual(again, ships) {
				t.Errorf("after the question by id, stored_ships is\n%v\nbefore it\n%v", again, ships)
			}
		})
	})

	t.Run("a_sold_ship_is_refused", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			want := fmt.Sprintf("No ship of the player has the id %d: it is not the ship the player flies", soldCobra)
			for tool, args := range map[string]map[string]any{
				"ship_loadout":     byID(soldCobra),
				"engineering_plan": planFor(soldCobra),
			} {
				text := refusal(t, p, tool, args)
				if !strings.HasPrefix(text, want) || !strings.Contains(text, "A ship that was sold is no longer the player's") {
					t.Errorf("%s refuses the sold ship with %q", tool, text)
				}
			}
			rows, _ := session(t, p)("stored_ships", map[string]any{})["ships"].([]any)
			for _, r := range rows {
				if row, _ := r.(map[string]any); row["id"] == float64(soldCobra) {
					t.Errorf("stored_ships lists the sold ship: %v", row)
				}
			}
		})
	})

	t.Run("an_unknown_id_is_refused", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			// 0 is an id, given, of no ship of the folder's.
			for _, id := range []int{unknownShip, 0} {
				want := fmt.Sprintf("No ship of the player has the id %d: ", id)
				for tool, args := range map[string]map[string]any{
					"ship_loadout":     byID(id),
					"engineering_plan": planFor(id),
				} {
					if text := refusal(t, p, tool, args); !strings.HasPrefix(text, want) {
						t.Errorf("%s refuses the id %d with %q", tool, id, text)
					}
				}
			}
		})
	})

	t.Run("a_stored_ship_no_loadout_line_names", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got := session(t, p)("ship_loadout", byID(remoteType6))
			checkStoredShip(t, got, remoteType6, "Type-6 Transporter")
			if _, ok := got["modules"]; ok {
				t.Errorf("modules = %v, want none: no loadout line names the ship", got["modules"])
			}
			entry := notKnownEntry(got, "loadout")
			if entry == nil {
				t.Fatalf("not_known %v does not list the loadout", got["not_known"])
			}
			if why, _ := entry["why"].(string); strings.Contains(why, "has not written it yet") {
				t.Errorf("the loadout of a ship in storage is said not to be written yet: %q", why)
			}
			checkNoDraw(t, got)
		})
	})

	t.Run("engineering_plan_for_a_stored_ship", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			ask := session(t, p)
			got := ask("engineering_plan", planFor(storedAsp))
			checkStoredShip(t, got, storedAsp, "Asp Explorer")
			if got["loadout_as_of"] != aspLoadoutAt.Format(time.RFC3339) {
				t.Errorf("loadout_as_of = %#v, want the stored ship's loadout line's", got["loadout_as_of"])
			}
			starts, _ := firstEntry(t, got)["starts_at"].(map[string]any)
			if starts["grade"] != 4.0 || starts["from"] != "loadout" || got["rolls_total"] != 8.0 {
				t.Errorf("the plan starts at %v with %v rolls, want grade 4 from the loadout and 8 rolls", starts, got["rolls_total"])
			}
			// The same plan for the ship flown starts from nothing, and gives
			// that ship by its type and id alone, not by the name and the
			// ident of its loadout line.
			flown := ask("engineering_plan", planFor(nil))
			if starts, _ := firstEntry(t, flown)["starts_at"].(map[string]any); starts["from"] != "nothing" {
				t.Errorf("for the ship flown the plan starts at %v, want from nothing", starts)
			}
			if want := map[string]any{"type": "Python", "id": float64(flownPython)}; !reflect.DeepEqual(flown["ship"], want) {
				t.Errorf("without ship_id the plan gives the ship %v, want exactly %v", flown["ship"], want)
			}
			for _, key := range []string{"loadout_as_of", "ship_in_storage"} {
				if v, ok := flown[key]; ok {
					t.Errorf("without ship_id the plan gives %s %v", key, v)
				}
			}
		})
	})

	t.Run("material_trade_plans_for_the_ship_flown", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			ask := session(t, p)
			// The ship flown's drive has no engineering, so its plan needs the
			// wake echoes of grades 1 and 2; the stored ship's, at grade 4,
			// needs none.
			flownNeed, ok := need(ask("engineering_plan", planFor(nil)), wakeEchoes)
			if !ok || flownNeed <= 0 {
				t.Fatalf("the ship flown's plan needs no %s, so the case shows nothing", wakeEchoes)
			}
			if n, ok := need(ask("engineering_plan", planFor(storedAsp)), wakeEchoes); ok {
				t.Fatalf("the stored ship's plan needs %v %s, so the case shows nothing", n, wakeEchoes)
			}
			got := ask("material_trade", map[string]any{"material": fsdTelemetry, "count": 1, "plan": rangeEntry()})
			options, _ := got["options"].([]any)
			found := false
			for _, o := range options {
				option, _ := o.(map[string]any)
				if pay, _ := option["pay"].(map[string]any); pay["symbol"] == wakeEchoes {
					found = true
					if option["kept_for_plan"] != flownNeed {
						t.Errorf("kept_for_plan = %#v, want %v: what the ship flown's plan needs", option["kept_for_plan"], flownNeed)
					}
				}
			}
			if !found {
				t.Errorf("no option pays with %s: %v", wakeEchoes, got["options"])
			}
		})
	})

	t.Run("stored_ships_rebuy", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got := session(t, p)("stored_ships", map[string]any{})
			rows := map[float64]map[string]any{}
			list, _ := got["ships"].([]any)
			for _, r := range list {
				row, _ := r.(map[string]any)
				id, _ := row["id"].(float64)
				rows[id] = row
			}
			if len(rows) != 2 {
				t.Fatalf("ships = %v, want the Asp Explorer and the Type-6", got["ships"])
			}
			if asp := rows[storedAsp]; asp["rebuy_cost_cr"] != float64(aspRebuy) || asp["rebuy_as_of"] != aspLoadoutAt.Format(time.RFC3339) {
				t.Errorf("the Asp Explorer's row is %v, want the rebuy cost of its loadout line, as of that line", asp)
			}
			if type6 := rows[remoteType6]; type6["rebuy_cost_cr"] != nil || type6["rebuy_as_of"] != nil {
				t.Errorf("the Type-6's row is %v, want no rebuy cost: no loadout line names it", type6)
			}
			if notKnownEntry(got, "ships[].rebuy_cost_cr") == nil {
				t.Errorf("not_known %v does not say why the Type-6 has no rebuy cost", got["not_known"])
			}
			if _, ok := got["rebuy_cost_note"]; ok {
				t.Errorf("rebuy_cost_note = %v, want none: no rebuy cost listed is 0", got["rebuy_cost_note"])
			}
			if flying, _ := got["flying"].(map[string]any); flying["id"] != float64(flownPython) || flying["rebuy_cost_cr"] != nil {
				t.Errorf("flying = %v, want the Python, with no rebuy cost", got["flying"])
			}
		})
	})
}
