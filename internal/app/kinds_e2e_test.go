package app

import (
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestAWordForSeveralKindsThroughTheReader checks, end to end through the
// real reader, a word that several kinds of module share: a ship with a
// collector and a prospector limpet controller, each a kind of its own, has
// both listed in full by ship_loadout for "limpet controller", and no other
// module.
func TestAWordForSeveralKindsThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }

	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1),
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: sec(1)}.Line(),
		journaltest.LoadGame{At: sec(1)}.Line(),
		journaltest.Location{At: sec(5), Docked: true}.Line(),
		journaltest.Loadout{At: sec(10), Modules: []journaltest.Module{
			{Slot: "PowerPlant", Item: "int_powerplant_size2_class1", Priority: 1},
			{Slot: "FrameShiftDrive", Item: "int_hyperdrive_size5_class5"},
			{Slot: "Slot02_Size5", Item: "int_dronecontrol_collection_size5_class5"},
			{Slot: "Slot03_Size3", Item: "int_dronecontrol_prospector_size3_class5"},
		}}.Line(),
	)

	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs, _ := connectToJournals(t, f.Dir(), sec(60), p)
		text, got := mcptest.Answer(t, callTool(t, cs, loadoutTool, map[string]any{"modules": []string{"limpet controller"}}))
		rows, _ := got["modules"].([]any)
		var slots []string
		for _, r := range rows {
			row, _ := r.(map[string]any)
			slot, _ := row["slot"].(string)
			slots = append(slots, slot)
			if _, ok := row["modified_values"].([]any); !ok {
				t.Errorf("%s is not listed in full: modified_values = %v", slot, row["modified_values"])
			}
		}
		if !slices.Equal(slots, []string{"Slot02_Size5", "Slot03_Size3"}) {
			t.Errorf("ship_loadout lists %q for limpet controller, want both limpet controllers: %s", slots, text)
		}
	})
}

// TestAKindsOwnNameThroughTheReader checks, end to end through the real
// reader, that a kind's own name finds every module of the kind, whatever
// the table names its model: a list of stored modules that holds a plain
// frame shift drive, one with supercruise overcharge and a fuel scoop gives
// both drives for "frame shift drive", and only the overcharge drive for its
// full name.
func TestAKindsOwnNameThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	const (
		plainDrive      = "int_hyperdrive_size5_class5"
		overchargeDrive = "int_hyperdrive_overcharge_size5_class5"
		fuelScoop       = "int_fuelscoop_size3_class5"
	)

	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1),
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: sec(1)}.Line(),
		journaltest.LoadGame{At: sec(1)}.Line(),
		journaltest.Location{At: sec(5), Docked: true}.Line(),
		journaltest.Loadout{At: sec(10)}.Line(),
		journaltest.StoredModules{At: sec(20), Items: []journaltest.ListedModule{
			{Name: plainDrive, StorageSlot: 1},
			{Name: overchargeDrive, StorageSlot: 2},
			{Name: fuelScoop, StorageSlot: 3},
		}}.Line(),
	)

	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		cs, _ := connectToJournals(t, f.Dir(), sec(60), p)
		codes := func(t *testing.T, word string) []string {
			t.Helper()
			text, got := mcptest.Answer(t, callTool(t, cs, "stored_modules", map[string]any{"module": word}))
			rows, ok := got["modules"].([]any)
			if !ok {
				t.Fatalf("modules = %v, want a list: %s", got["modules"], text)
			}
			var out []string
			for _, r := range rows {
				row, _ := r.(map[string]any)
				code, _ := row["code"].(string)
				out = append(out, code)
			}
			slices.Sort(out)
			return out
		}
		// In the order of their codes, as codes sorts them.
		if got, want := codes(t, "frame shift drive"), []string{overchargeDrive, plainDrive}; !slices.Equal(got, want) {
			t.Errorf("stored_modules keeps %q for frame shift drive, want both drives %q", got, want)
		}
		if got := codes(t, "Frame Shift Drive with Supercruise Overcharge"); !slices.Equal(got, []string{overchargeDrive}) {
			t.Errorf("stored_modules keeps %q for the overcharge drive's full name, want that drive alone", got)
		}
	})
}
