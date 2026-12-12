package app

import (
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// TestRebuyAndAmmunitionThroughTheReader checks, end to end through the real
// reader and on both protocol paths, the rebuy cost and the ammunition that
// ship_loadout shows from the game's last Loadout line. Every figure is made
// up.
//
//   - given: a line with a rebuy cost and a multi-cannon with ammunition:
//     the cost, the two counts on the cannon's row and the note on how old
//     they are; no other row has ammunition, and nothing of them is in
//     not_known.
//   - a_module_bought_since: a module that is no passenger cabin bought into
//     a slot after the line: the rebuy cost is still the line's, the warning
//     names the rebuy cost among the figures older than the modules, the
//     module bought has no ammunition, and not_known lists
//     modules[].ammo_in_clip and modules[].ammo_in_hopper for its slot.
//   - values_of_another_kind: a rebuy cost written as a text and a clip
//     written with a fraction: the loadout is answered as before, not_known
//     lists rebuy_cost_cr, and the module's row has no ammo_in_clip but
//     keeps its hopper.
//   - a_rebuy_cost_of_zero: the cost is 0, with the note on a 0.
//   - a_passenger_cabin: a cabin whose AmmoInClip, by the journal's
//     documentation its number of places, is given, and no module with
//     ammunition: the cabin's row has none, and the answer has no
//     ammunition_note.
func TestRebuyAndAmmunitionThroughTheReader(t *testing.T) {
	at := time.Date(2026, 12, 1, 18, 0, 0, 0, time.UTC)
	sec := func(n int) time.Time { return at.Add(time.Duration(n) * time.Second) }
	askedAt := sec(600)

	const (
		rebuy      = 2468000
		cannonSlot = "MediumHardpoint2"
		laserSlot  = "MediumHardpoint1"
		cabinSlot  = "Slot03_Size4"
		// zeroNote is the note on a rebuy cost of 0, word for word.
		zeroNote = "The game wrote a rebuy cost of 0 with this ship's last loadout. " +
			"It has been seen to write 0 with the first loadout of a ship and a cost above 0 with the next, " +
			"so a 0 is not known to be what a rebuy would cost. " +
			"The game writes the ship's next loadout when the player leaves outfitting, boards the ship or logs in aboard it."
		// ammunitionWords begin the note on how old the ammunition is.
		ammunitionWords = "ammo_in_clip and ammo_in_hopper are what the game wrote with this ship's loadout, at loadout_as_of, not the counts now"
		// olderWords are the words of the warning that name the rebuy cost
		// among the figures older than the modules.
		olderWords = "the jump range, masses, capacities and rebuy cost are the game's figures from before that change"
	)
	plant := journaltest.Module{Slot: "PowerPlant", Item: "int_powerplant_size5_class2", Priority: 1}
	laser := journaltest.Module{Slot: laserSlot, Item: "hpt_pulselaser_gimbal_medium", Priority: 3}
	cannon := journaltest.Module{Slot: cannonSlot, Item: "hpt_multicannon_gimbal_medium", Priority: 3, AmmoInClip: 90, AmmoInHopper: 2100}

	// loadout returns a login block and the ship's loadout, with the rebuy
	// cost and the modules given, and the lines after it.
	loadout := func(rebuy any, modules []journaltest.Module, after ...string) []string {
		return append([]string{
			journaltest.Fileheader{At: at}.Line(),
			journaltest.Commander{At: sec(1)}.Line(),
			journaltest.LoadGame{At: sec(1)}.Line(),
			journaltest.Location{At: sec(5), Docked: true}.Line(),
			journaltest.Missions{At: sec(10)}.Line(),
			journaltest.Loadout{At: sec(15), Rebuy: rebuy, Modules: modules}.Line(),
		}, after...)
	}
	ask := func(t *testing.T, lines []string, check func(t *testing.T, text string, got map[string]any)) {
		t.Helper()
		f := journaltest.New(t)
		f.Journal(journaltest.Name(at, 1), lines...)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			cs, _ := connectToJournals(t, f.Dir(), askedAt, p)
			text, got := mcptest.Answer(t, callTool(t, cs, loadoutTool, map[string]any{}))
			check(t, text, got)
		})
	}

	t.Run("given", func(t *testing.T) {
		ask(t, loadout(rebuy, []journaltest.Module{plant, laser, cannon}), func(t *testing.T, text string, got map[string]any) {
			if got["rebuy_cost_cr"] != float64(rebuy) {
				t.Errorf("rebuy_cost_cr = %v, want %d: %s", got["rebuy_cost_cr"], rebuy, text)
			}
			if _, ok := got["rebuy_cost_note"]; ok {
				t.Errorf("a rebuy cost above 0 has a note: %s", text)
			}
			for slot, row := range moduleRowsBySlot(t, got) {
				clip, hopper := row["ammo_in_clip"], row["ammo_in_hopper"]
				if slot == cannonSlot {
					if clip != 90.0 || hopper != 2100.0 {
						t.Errorf("the cannon's ammunition = %v and %v, want 90 and 2100: %s", clip, hopper, text)
					}
				} else if clip != nil || hopper != nil {
					t.Errorf("the module in %s has ammunition %v and %v, want none: %s", slot, clip, hopper, text)
				}
			}
			if note, _ := got["ammunition_note"].(string); !strings.HasPrefix(note, ammunitionWords) {
				t.Errorf("ammunition_note = %q, want one that starts %q", note, ammunitionWords)
			}
			for _, part := range []string{"rebuy_cost_cr", "modules[].ammo_in_clip", "modules[].ammo_in_hopper"} {
				if notKnownEntry(got, part) != nil {
					t.Errorf("not_known lists %s: %s", part, text)
				}
			}
		})
	})

	t.Run("a_module_bought_since", func(t *testing.T) {
		lines := loadout(rebuy, []journaltest.Module{plant, cannon},
			journaltest.ModuleBuy{At: sec(30), Slot: laserSlot, BuyItem: "hpt_pulselaser_fixed_medium"}.Line())
		ask(t, lines, func(t *testing.T, text string, got map[string]any) {
			if got["rebuy_cost_cr"] != float64(rebuy) {
				t.Errorf("rebuy_cost_cr = %v, want the loadout line's %d: %s", got["rebuy_cost_cr"], rebuy, text)
			}
			if !anyWarningHolds(got, olderWords) {
				t.Errorf("no warning holds %q: %s", olderWords, text)
			}
			rows := moduleRowsBySlot(t, got)
			bought, ok := rows[laserSlot]
			if !ok {
				t.Fatalf("the module bought is not listed: %s", text)
			}
			if bought["ammo_in_clip"] != nil || bought["ammo_in_hopper"] != nil {
				t.Errorf("the module bought has ammunition: %v", bought)
			}
			if rows[cannonSlot]["ammo_in_clip"] != 90.0 {
				t.Errorf("the cannon lost its ammunition to a module bought in another slot: %v", rows[cannonSlot])
			}
			for _, part := range []string{"modules[].ammo_in_clip", "modules[].ammo_in_hopper"} {
				entry := notKnownEntry(got, part)
				if entry == nil {
					t.Errorf("not_known lacks %s: %s", part, text)
					continue
				}
				if why, _ := entry["why"].(string); !strings.Contains(why, laserSlot) || strings.Contains(why, cannonSlot) {
					t.Errorf("not_known %s = %q, want the slot of the module bought alone", part, why)
				}
			}
		})
	})

	t.Run("values_of_another_kind", func(t *testing.T) {
		odd := cannon
		odd.AmmoInClip = 90.5
		ask(t, loadout("2468000", []journaltest.Module{plant, laser, odd}), func(t *testing.T, text string, got map[string]any) {
			if _, ok := got["rebuy_cost_cr"]; ok {
				t.Errorf("a rebuy cost written as a text is given: %s", text)
			}
			if notKnownEntry(got, "rebuy_cost_cr") == nil {
				t.Errorf("not_known lacks rebuy_cost_cr: %s", text)
			}
			if notKnownEntry(got, "loadout") != nil || got["max_jump_range_ly"] == nil {
				t.Errorf("the loadout is not answered as before: %s", text)
			}
			rows := moduleRowsBySlot(t, got)
			if len(rows) != 3 {
				t.Errorf("%d modules are listed, want the line's 3: %s", len(rows), text)
			}
			row := rows[cannonSlot]
			if row["ammo_in_clip"] != nil || row["ammo_in_hopper"] != 2100.0 {
				t.Errorf("the cannon's ammunition = %v and %v, want no clip and the hopper's 2100", row["ammo_in_clip"], row["ammo_in_hopper"])
			}
		})
	})

	t.Run("a_rebuy_cost_of_zero", func(t *testing.T) {
		ask(t, loadout(0, []journaltest.Module{plant}), func(t *testing.T, text string, got map[string]any) {
			if got["rebuy_cost_cr"] != 0.0 {
				t.Errorf("rebuy_cost_cr = %v, want 0: %s", got["rebuy_cost_cr"], text)
			}
			if got["rebuy_cost_note"] != zeroNote {
				t.Errorf("rebuy_cost_note = %q, want %q", got["rebuy_cost_note"], zeroNote)
			}
		})
	})

	t.Run("a_passenger_cabin", func(t *testing.T) {
		cabin := journaltest.Module{Slot: cabinSlot, Item: "int_passengercabin_size4_class1", AmmoInClip: 8}
		ask(t, loadout(rebuy, []journaltest.Module{plant, laser, cabin}), func(t *testing.T, text string, got map[string]any) {
			row, ok := moduleRowsBySlot(t, got)[cabinSlot]
			if !ok {
				t.Fatalf("the cabin is not listed: %s", text)
			}
			if row["ammo_in_clip"] != nil || row["ammo_in_hopper"] != nil {
				t.Errorf("the cabin's places are shown as ammunition: %v", row)
			}
			if _, ok := got["ammunition_note"]; ok {
				t.Errorf("an answer with no ammunition has a note: %s", text)
			}
			for _, part := range []string{"modules[].ammo_in_clip", "modules[].ammo_in_hopper"} {
				if notKnownEntry(got, part) != nil {
					t.Errorf("not_known lists %s: %s", part, text)
				}
			}
		})
	})
}

// moduleRowsBySlot returns the rows of an answer of ship_loadout by slot.
func moduleRowsBySlot(t *testing.T, got map[string]any) map[string]map[string]any {
	t.Helper()
	list, ok := got["modules"].([]any)
	if !ok {
		t.Fatalf("modules = %v, want a list", got["modules"])
	}
	rows := map[string]map[string]any{}
	for _, v := range list {
		row, _ := v.(map[string]any)
		slot, _ := row["slot"].(string)
		rows[slot] = row
	}
	return rows
}

// notKnownEntry returns the entry of not_known that names part, or nil.
func notKnownEntry(got map[string]any, part string) map[string]any {
	list, _ := got["not_known"].([]any)
	for _, v := range list {
		if entry, _ := v.(map[string]any); entry["part"] == part {
			return entry
		}
	}
	return nil
}

// anyWarningHolds reports whether a warning of the answer holds words.
func anyWarningHolds(got map[string]any, words string) bool {
	list, _ := got["warnings"].([]any)
	for _, v := range list {
		if s, _ := v.(string); strings.Contains(s, words) {
			return true
		}
	}
	return false
}
