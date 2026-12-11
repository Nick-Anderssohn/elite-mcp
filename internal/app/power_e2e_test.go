package app

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// loadoutTool is the state tool that shows the power draw.
const loadoutTool = "ship_loadout"

// TestPowerDrawFromAnEarlierSession checks, end to end through the real
// reader, the draw of a ModulesInfo.json written in an earlier session, as
// the game leaves it at the start of most sessions: with nothing changed
// since, the server reads the journals back to the file's time and the draw
// is not stale; with a roll in a later journal file, it is stale and carries
// the warning; a file that does not list the ship's power plant, last
// written in another vessel, gives no draw and names power.draw_mw in
// not_known; a module the file lists with no figure has none, and the draw
// is the sum of the others; a file written while the player's ship was
// another gives no draw; and a file written before the player left the ship
// for another and came back is used, stale.
func TestPowerDrawFromAnEarlierSession(t *testing.T) {
	first := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	panel := first.Add(30 * time.Minute)
	second := first.Add(24 * time.Hour)
	rolled := second.Add(10 * time.Minute)
	askedAt := second.Add(20 * time.Minute)

	modules := []journaltest.Module{
		{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
		{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5"},
		{Slot: "LifeSupport", Item: "int_lifesupport_size1_class1"},
	}
	// loginWith is a login aboard the default ship with the modules mods.
	loginWith := func(at time.Time, mods []journaltest.Module) []string {
		return []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
			journaltest.Location{At: at.Add(10 * time.Second), Docked: true}.Line(),
			journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
			journaltest.Loadout{At: at.Add(16 * time.Second), Modules: mods}.Line(),
		}
	}
	// The ship's own file lists its power plant, with a draw of 0, as the
	// game's does. The draws sum to 0.75.
	ownFile := journaltest.ModulesInfo{At: panel, Modules: []journaltest.ModuleDraw{
		{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Power: 0, Priority: 1},
		{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5", Power: 0.5},
		{Slot: "LifeSupport", Item: "int_lifesupport_size1_class1", Power: 0.25},
	}}
	// A file written in another vessel lists no power plant of the ship's.
	otherVessel := journaltest.ModulesInfo{At: panel, Modules: []journaltest.ModuleDraw{
		{Slot: "LifeSupport", Item: "int_lifesupport_size1_class1", Power: 0.25},
	}}
	roll := journaltest.EngineerCraft{
		At: rolled, Slot: "FrameShiftDrive", Module: "int_hyperdrive_size5_class5",
		Engineering: journaltest.Engineering{BlueprintName: "FSD_LongRange", Level: 1, Quality: 0.5},
	}.Line()

	// folderWith writes two sessions a day apart aboard a ship with the
	// modules mods, the power file written in the first, and the lines after
	// in the second.
	folderWith := func(t *testing.T, mods []journaltest.Module, power journaltest.ModulesInfo, after ...string) string {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(first, 1), loginWith(first, mods)...)
		f.Journal(journaltest.Name(second, 1), append(loginWith(second, mods), after...)...)
		f.WriteSide(journaltest.ModulesInfoFile, power.Content())
		return f.Dir()
	}
	folder := func(t *testing.T, power journaltest.ModulesInfo, after ...string) string {
		t.Helper()
		return folderWith(t, modules, power, after...)
	}
	// ask returns the answer of ship_loadout, its power, and the number of
	// journal files the call read from.
	ask := func(t *testing.T, dir string, p mcptest.Path) (got, power map[string]any, walked any) {
		t.Helper()
		cs, logs := connectToJournals(t, dir, askedAt, p)
		_, got = mcptest.Answer(t, callTool(t, cs, loadoutTool, map[string]any{}))
		power, _ = got["power"].(map[string]any)
		return got, power, countsOf(t, oneToolCall(t, logs))["files_walked"]
	}

	t.Run("nothing_changed_since", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got, power, walked := ask(t, folder(t, ownFile), p)
			if walked != 2.0 {
				t.Errorf("the call read from %v journal files, want 2: back to the power file's time", walked)
			}
			if power["draw_is_stale"] != false || power["draw_mw"] != 0.75 || power["draw_as_of"] != panel.Format(time.RFC3339) {
				t.Errorf("power = %v, want the file's draw of 0.75 MW at %s, not stale", power, panel.Format(time.RFC3339))
			}
			if w := powerWarnings(got); len(w) != 0 {
				t.Errorf("warnings %q, want none about the power draw", w)
			}
			if notKnownNames(got, "power.draw_mw") {
				t.Errorf("not_known names power.draw_mw, and the draw is known: %v", got["not_known"])
			}
		})
	})

	t.Run("a_roll_since", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got, power, _ := ask(t, folder(t, ownFile, roll), p)
			if power["draw_is_stale"] != true || power["draw_mw"] != 0.75 {
				t.Errorf("power = %v, want the file's draw of 0.75 MW, stale", power)
			}
			if w := powerWarnings(got); len(w) != 1 {
				t.Errorf("warnings %v, want the one that the power draw may be out of date", got["warnings"])
			}
		})
	})

	t.Run("written_in_another_vessel", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got, power, _ := ask(t, folder(t, otherVessel), p)
			for _, field := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
				if _, ok := power[field]; ok {
					t.Errorf("power has %s, and the file is not the ship's: %v", field, power)
				}
			}
			if !notKnownNames(got, "power.draw_mw") {
				t.Errorf("not_known does not name power.draw_mw: %v", got["not_known"])
			}
			if w := powerWarnings(got); len(w) != 0 {
				t.Errorf("warnings %q, want none about the power draw: it is left out", w)
			}
			for _, row := range got["modules"].([]any) {
				if r, _ := row.(map[string]any); r["power_mw"] != nil {
					t.Errorf("the module in %v takes a figure from a file not the ship's: %v", r["slot"], r)
				}
			}
		})
	})

	t.Run("a_module_with_no_figure", func(t *testing.T) {
		// A hull reinforcement package, fitted and listed by the file with no
		// Power and no Priority, as the game has been seen to list one.
		reinforced := append(slices.Clone(modules), journaltest.Module{Slot: "Slot04_Size2", Item: "int_hullreinforcement_size2_class1"})
		file := journaltest.ModulesInfo{At: panel, Modules: append(slices.Clone(ownFile.Modules),
			journaltest.ModuleDraw{Slot: "Slot04_Size2", Item: "int_hullreinforcement_size2_class1", Omit: []string{"Power", "Priority"}})}
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got, power, _ := ask(t, folderWith(t, reinforced, file), p)
			if power["draw_mw"] != 0.75 || power["draw_is_stale"] != false || power["draw_as_of"] != panel.Format(time.RFC3339) {
				t.Errorf("power = %v, want the sum of the figures given, 0.75 MW at %s, not stale", power, panel.Format(time.RFC3339))
			}
			want := map[string]any{"PowerPlant": 0.0, "FrameShiftDrive": 0.5, "LifeSupport": 0.25}
			rows := 0
			for _, row := range got["modules"].([]any) {
				r, _ := row.(map[string]any)
				figure, has := r["power_mw"]
				if r["slot"] == "Slot04_Size2" {
					if has {
						t.Errorf("the module the file lists with no figure has power_mw %v", figure)
					}
					rows++
					continue
				}
				if w, ok := want[r["slot"].(string)]; ok {
					rows++
					if figure != w {
						t.Errorf("the module in %v has power_mw %v, want %v", r["slot"], figure, w)
					}
				}
			}
			if rows != 4 {
				t.Errorf("%d of the four modules listed: %v", rows, got["modules"])
			}
			if w := fileWarnings(got, "power draw", "ModulesInfo.json"); len(w) != 0 {
				t.Errorf("warnings %q, want none about the power file", w)
			}
			if notKnownNames(got, "power.draw_mw") {
				t.Errorf("not_known names power.draw_mw, and the draw is known: %v", got["not_known"])
			}
		})
	})

	// The ship flown before the swap back is the other ship, the default
	// ship's id and type swapped for those of DefaultOtherShip.
	toOther := journaltest.ShipyardSwap{At: second.Add(5 * time.Minute)}.Line()
	otherLoadout := journaltest.Loadout{
		At: second.Add(6 * time.Minute), Ship: journaltest.DefaultOtherShip, ShipID: journaltest.DefaultOtherShipID, Modules: modules,
	}.Line()

	t.Run("written_aboard_another_ship", func(t *testing.T) {
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got, power, _ := ask(t, folder(t, ownFile, toOther, otherLoadout), p)
			for _, field := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
				if _, ok := power[field]; ok {
					t.Errorf("power has %s, and the file was written aboard another ship: %v", field, power)
				}
			}
			why := notKnownWhy(got, "power.draw_mw")
			const wantWhy = "The journals show that the game's power file, ModulesInfo.json, was last written while the player's ship was another than the one flown now, " +
				"so its figures are not this ship's and are left out."
			if why != wantWhy {
				t.Errorf("not_known's why of power.draw_mw = %v, want %q; not_known: %v", why, wantWhy, got["not_known"])
			}
			rows, _ := got["modules"].([]any)
			if len(rows) == 0 {
				t.Errorf("no module listed, want the loadout of the ship flown now: %v", got)
			}
			for _, row := range rows {
				if r, _ := row.(map[string]any); r["power_mw"] != nil {
					t.Errorf("the module in %v takes a figure from a file of another ship: %v", r["slot"], r)
				}
			}
			if w := powerWarnings(got); len(w) != 0 {
				t.Errorf("warnings %q, want none about the power draw: it is left out", w)
			}
		})
	})

	t.Run("away_and_back", func(t *testing.T) {
		back := journaltest.ShipyardSwap{
			At: second.Add(10 * time.Minute), ShipType: journaltest.DefaultShipCode, ShipTypeLocalised: journaltest.DefaultShipLocalised,
			ShipID: journaltest.DefaultShipID, OldShip: journaltest.DefaultOtherShip, OldShipID: journaltest.DefaultOtherShipID,
		}.Line()
		ownLoadout := journaltest.Loadout{At: second.Add(11 * time.Minute), Modules: modules}.Line()
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			got, power, _ := ask(t, folder(t, ownFile, toOther, otherLoadout, back, ownLoadout), p)
			if power["draw_mw"] != 0.75 || power["draw_is_stale"] != true || power["draw_as_of"] != panel.Format(time.RFC3339) {
				t.Errorf("power = %v, want the file's draw of 0.75 MW at %s, stale", power, panel.Format(time.RFC3339))
			}
			const stale = "The power draw may be out of date: a module changed, or the player left the ship for another and came back, " +
				"after the game last wrote its power figures, or the journals read do not show the player's ship at that time, " +
				"and then cannot show what changed since or which ship the figures are of. "
			w := powerWarnings(got)
			if len(w) != 1 || !strings.HasPrefix(w[0], stale) {
				t.Errorf("warnings %q, want the one that begins %q", w, stale)
			}
		})
	})
}

// fileWarnings returns the warnings of an answer that hold any of words.
func fileWarnings(got map[string]any, words ...string) []string {
	var out []string
	list, _ := got["warnings"].([]any)
	for _, w := range list {
		s, _ := w.(string)
		for _, word := range words {
			if strings.Contains(s, word) {
				out = append(out, s)
				break
			}
		}
	}
	return out
}

// powerWarnings returns the warnings of an answer that are about the power
// draw.
func powerWarnings(got map[string]any) []string {
	var out []string
	list, _ := got["warnings"].([]any)
	for _, w := range list {
		if s, _ := w.(string); strings.Contains(s, "power draw") {
			out = append(out, s)
		}
	}
	return out
}

// notKnownNames says whether an answer's not_known names part.
func notKnownNames(got map[string]any, part string) bool {
	list, _ := got["not_known"].([]any)
	for _, e := range list {
		if m, _ := e.(map[string]any); m["part"] == part {
			return true
		}
	}
	return false
}
