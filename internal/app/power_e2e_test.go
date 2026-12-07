package app

import (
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
// the warning; and a file that does not list the ship's power plant, last
// written in another vessel, gives no draw and names power.draw_mw in
// not_known.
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
	login := func(at time.Time) []string {
		return []string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: at.Add(5 * time.Second)}.Line(),
			journaltest.LoadGame{At: at.Add(5 * time.Second)}.Line(),
			journaltest.Location{At: at.Add(10 * time.Second), Docked: true}.Line(),
			journaltest.Missions{At: at.Add(15 * time.Second)}.Line(),
			journaltest.Loadout{At: at.Add(16 * time.Second), Modules: modules}.Line(),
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

	// folder writes two sessions a day apart, the power file written in the
	// first, and the lines after in the second.
	folder := func(t *testing.T, power journaltest.ModulesInfo, after ...string) string {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(first, 1), login(first)...)
		f.Journal(journaltest.Name(second, 1), append(login(second), after...)...)
		f.WriteSide(journaltest.ModulesInfoFile, power.Content())
		return f.Dir()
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
