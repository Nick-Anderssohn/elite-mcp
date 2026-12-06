package gamedata

import (
	"slices"
	"strings"
)

// SlotKind is the kind of slot a module sits in.
type SlotKind string

// The kinds of slot.
const (
	// SlotHardpoint is a weapon hardpoint: SmallHardpoint1 to HugeHardpoint2.
	SlotHardpoint SlotKind = "hardpoint"
	// SlotUtility is a utility mount: TinyHardpoint1 and on.
	SlotUtility SlotKind = "utility"
	// SlotCore is a core internal: armour, power plant, thrusters, frame
	// shift drive, life support, power distributor, sensors, fuel tank.
	SlotCore SlotKind = "core_internal"
	// SlotOptional is an optional internal: Slot01_Size6 and on, and the
	// military slots.
	SlotOptional SlotKind = "optional_internal"
	// SlotCosmetic is a slot that changes only how the ship looks or
	// sounds: paint, decals, name plates, bobbleheads, ship kits, colours,
	// the cockpit and the voice.
	SlotCosmetic SlotKind = "cosmetic"
	// SlotOther is a slot the rule does not recognise. It is shown.
	SlotOther SlotKind = "other"
)

// coreSlots are the core internal slots, in normal form.
var coreSlots = []string{
	"armour", "powerplant", "mainengines", "frameshiftdrive",
	"lifesupport", "powerdistributor", "radar", "fueltank",
}

// cosmeticPrefixes start the names of the cosmetic slots, in normal form.
var cosmeticPrefixes = []string{
	"paintjob", "decal", "shipname", "shipid", "bobble", "shipkit",
	"weaponcolour", "enginecolour", "vesselvoice", "shipcockpit",
}

// SlotKindOf says what kind of slot a slot name is. It is a rule over the
// name, in normal form, not a table:
//
//   - "smallhardpointN", "mediumhardpointN", "largehardpointN" and
//     "hugehardpointN" are hardpoints, and "tinyhardpointN" a utility mount;
//   - the eight core slots by name ("PowerPlant", "MainEngines", "Radar" and
//     the rest) are core internals;
//   - "slotNN_sizeN" and "militaryNN" are optional internals;
//   - a name that starts like a paint job, a decal, a name plate
//     ("ShipName0", "ShipID1"), a bobblehead, a ship kit, a weapon or engine
//     colour, the voice or the cockpit is cosmetic;
//   - any other name is other.
func SlotKindOf(slot string) SlotKind {
	s := Normalize(slot)
	if size, n, ok := strings.Cut(s, "hardpoint"); ok && isDigits(n) {
		switch size {
		case "tiny":
			return SlotUtility
		case "small", "medium", "large", "huge":
			return SlotHardpoint
		}
	}
	if slices.Contains(coreSlots, s) {
		return SlotCore
	}
	if num, size, ok := strings.Cut(s, "_size"); ok && isDigits(size) {
		if n, ok := strings.CutPrefix(num, "slot"); ok && isDigits(n) {
			return SlotOptional
		}
	}
	if n, ok := strings.CutPrefix(s, "military"); ok && isDigits(n) {
		return SlotOptional
	}
	for _, p := range cosmeticPrefixes {
		if strings.HasPrefix(s, p) {
			return SlotCosmetic
		}
	}
	return SlotOther
}

// isDigits reports whether s is one or more ASCII digits.
func isDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
