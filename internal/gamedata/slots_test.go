package gamedata

import "testing"

// TestSlotKind checks the slot rule on the slot names the journal writes, in
// the forms it writes them.
func TestSlotKind(t *testing.T) {
	for _, tc := range []struct {
		kind  SlotKind
		slots []string
	}{
		{SlotHardpoint, []string{"SmallHardpoint1", "MediumHardpoint2", "LargeHardpoint1", "HugeHardpoint2", "largehardpoint4"}},
		{SlotUtility, []string{"TinyHardpoint1", "TinyHardpoint8"}},
		{SlotCore, []string{"Armour", "PowerPlant", "MainEngines", "FrameShiftDrive", "LifeSupport", "PowerDistributor", "Radar", "FuelTank"}},
		{SlotOptional, []string{"Slot01_Size6", "Slot10_Size2", "slot05_size4", "Military01", "Military02"}},
		{SlotCosmetic, []string{
			"PaintJob", "Decal1", "Decal3", "ShipName0", "ShipName1", "ShipID0", "ShipID1",
			"Bobble01", "Bobble10", "ShipKitSpoiler", "ShipKitWings", "ShipKitTail", "ShipKitBumper",
			"WeaponColour", "EngineColour", "VesselVoice", "ShipCockpit",
		}},
	} {
		t.Run(string(tc.kind), func(t *testing.T) {
			for _, slot := range tc.slots {
				if got := SlotKindOf(slot); got != tc.kind {
					t.Errorf("SlotKindOf(%q) = %q, want %q", slot, got, tc.kind)
				}
			}
		})
	}
	t.Run("unknown_slot_is_other", func(t *testing.T) {
		for _, slot := range []string{
			"CargoHatch", "PlanetaryApproachSuite", "DataLinkScanner", "CodexScanner", "",
			"SmallHardpoint", "GiantHardpoint1", "Slot_Size6", "SlotA1_Size6", "Slot01_SizeX", "MilitaryX",
		} {
			if got := SlotKindOf(slot); got != SlotOther {
				t.Errorf("SlotKindOf(%q) = %q, want %q", slot, got, SlotOther)
			}
		}
	})
}
