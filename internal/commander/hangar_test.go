package commander

import "testing"

// The made-up hangar of the tests of a stored ship's rebuy cost and of the
// questions that name a ship by its id. In an older file the commander logs
// in aboard ship 1, the Sidewinder of aboard, whose loadout line gives a
// rebuy cost; a roll takes its drive to grade 5; the game lists the stored
// ships, the Cobra, ship 7, at this station and the Type-6, ship 4, at
// another; the commander swaps into the Cobra, which stores the Sidewinder,
// and a roll after the swap is the Cobra's. In the newest file the commander
// logs in aboard the Cobra. So the Sidewinder is in storage with a loadout
// only the older file holds, patched by a roll no loadout line states, and
// the Type-6 is in storage with no loadout line.

// The made-up ships of the hangar.
const (
	storedSidewinder = ShipID(1)
	flownCobra       = ShipID(7)
	remoteType6      = ShipID(4)
)

// The made-up figures of the hangar.
const (
	hangarDay       = -5
	sidewinderRebuy = int64(25000)
	cobraRebuy      = int64(40000)
	cobraPlant      = "int_powerplant_size4_class2"
)

// hangarMinute returns the minute of the older file of the hangar at an
// offset from its start.
func hangarMinute(offset int) int { return dayStart(hangarDay) + offset }

// cobraHere is ship 7, a Cobra, as a list gives it among the ships here.
func cobraHere() ListedShip {
	return ListedShip{ShipID: flownCobra, TypeCode: "cobramkiii", TypeName: Some("Cobra Mk III"), Value: Some(int64(350000))}
}

// cobraSeen returns a loadout line of the Cobra: a stock power plant and a
// drive with no engineering, its name and ident, and its rebuy cost.
func cobraSeen(minutes int) ShipSeen {
	s := seen(minutes, flownCobra, plain("PowerPlant", cobraPlant), plain("FrameShiftDrive", fsdCode))
	s.TypeCode = "cobramkiii"
	s.ShipName, s.ShipIdent, s.Rebuy = Some("Made Up Seven"), Some("TP-07"), Some(cobraRebuy)
	return s
}

// sidewinderSeen returns a loadout line of the Sidewinder with the made-up
// modules and a rebuy cost.
func sidewinderSeen(minutes int, rebuy int64) ShipSeen {
	s := seen(minutes, storedSidewinder, fitted()...)
	s.ShipName, s.ShipIdent, s.Rebuy = Some("Made Up"), Some("TP-01"), Some(rebuy)
	return s
}

// loadedCobra returns a GameLoaded aboard the Cobra.
func loadedCobra(minutes int) GameLoaded {
	return GameLoaded{Stamp: st(minutes), AccountID: Some(pilotFID), Name: pilot,
		Vessel: Some("CobraMkIII"), VesselName: Some("Cobra Mk III"), ShipID: Some(flownCobra),
		ShipName: Some("Made Up Seven"), ShipIdent: Some("TP-07"), Credits: 2000}
}

// sidewinderRoll is the roll that takes the Sidewinder's drive to grade 5, a
// quarter through it.
func sidewinderRoll(minutes int) ModuleEngineered {
	return roll(minutes, Engineering{Engineer: Some(felicity), EngineerID: Some(felicityID), BlueprintID: Some(fsdLongRangeG5),
		BlueprintName: Some("FSD_LongRange"), Level: Some(5), Quality: Some(0.25)})
}

// hangarOlder is the older file of the hangar.
func hangarOlder() *fakeFile {
	m := dayStart(hangarDay)
	return file(hangarDay,
		login(m, pilot, pilotFID),
		loadedShip(m, pilot, pilotFID, 1000),
		locatedDocked(m+1, "Sol", lincoln, "Orbis"),
		LoginListsArrived{Stamp: st(m + 1)},
		sidewinderSeen(m+1, sidewinderRebuy),
		sidewinderRoll(m+3),
		shipList(m+4, []ListedShip{cobraHere()}, type6At("Alpha Centauri", huttonMarket)),
		swapTo(m+5, "cobramkiii", flownCobra),
		cobraSeen(m+6),
		// A roll after the swap is the Cobra's: it names no ship.
		roll(m+7, Engineering{BlueprintName: Some("FSD_LongRange"), Level: Some(1), Quality: Some(0.5)}),
		GameClosed{Stamp: st(m + 8)},
	)
}

// hangarNewest is the newest file of the hangar: a login aboard the Cobra,
// with the materials and the engineers.
func hangarNewest() *fakeFile {
	return file(0,
		login(0, pilot, pilotFID),
		loadedCobra(0),
		locatedDocked(1, "Sol", lincoln, "Orbis"),
		LoginListsArrived{Stamp: st(1)},
		cobraSeen(1),
		listed(2, amt("iron", 10), amt("arsenic", 4)),
		theLoginList(2),
	)
}

// hangarFiles returns the files of the hangar, oldest first.
func hangarFiles() []*fakeFile { return []*fakeFile{hangarOlder(), hangarNewest()} }

// hangar returns a source over the hangar, with no side file.
func hangar() *fakeSource { return source(hangarFiles()...) }

func TestStoredShipRebuy(t *testing.T) {
	// storedAfter returns the Sidewinder in storage after a login aboard it,
	// the events, a list and a swap into the Cobra that stores it.
	storedAfter := func(t *testing.T, events ...Event) StoredShip {
		t.Helper()
		events = append(aboard(append([]Event{dockedAtLincoln(2)}, events...)...),
			shipList(20, []ListedShip{cobraHere()}, type6At("Alpha Centauri", huttonMarket)),
			swapTo(21, "cobramkiii", flownCobra), cobraSeen(22))
		return shipOf(t, ships(t, events...), storedSidewinder)
	}
	t.Run("from_the_last_loadout_line", func(t *testing.T) {
		got := storedAfter(t, sidewinderSeen(3, sidewinderRebuy))
		if got.Rebuy != Some(sidewinderRebuy) || got.RebuyAsOf != Some(at(3)) {
			t.Errorf("rebuy %v as of %v, want %d as of %v", got.Rebuy, got.RebuyAsOf, sidewinderRebuy, at(3))
		}
	})
	t.Run("a_later_loadout_line_replaces_it", func(t *testing.T) {
		got := storedAfter(t, sidewinderSeen(3, 0), sidewinderSeen(5, sidewinderRebuy))
		if got.Rebuy != Some(sidewinderRebuy) || got.RebuyAsOf != Some(at(5)) {
			t.Errorf("rebuy %v as of %v, want %d as of %v", got.Rebuy, got.RebuyAsOf, sidewinderRebuy, at(5))
		}
	})
	t.Run("a_module_line_does_not_change_it", func(t *testing.T) {
		got := storedAfter(t, sidewinderSeen(3, sidewinderRebuy), sidewinderRoll(4),
			ModuleSold{Stamp: st(5), Slot: "MediumHardpoint1", ShipID: Some(storedSidewinder)})
		if got.Rebuy != Some(sidewinderRebuy) || got.RebuyAsOf != Some(at(3)) {
			t.Errorf("rebuy %v as of %v, want %d as of %v: the loadout line's", got.Rebuy, got.RebuyAsOf, sidewinderRebuy, at(3))
		}
	})
	t.Run("none_without_a_loadout_line", func(t *testing.T) {
		// The Type-6 has no loadout line; the Sidewinder's line of aboard
		// gives no rebuy cost.
		events := append(aboard(dockedAtLincoln(2)),
			shipList(20, []ListedShip{cobraHere()}, type6At("Alpha Centauri", huttonMarket)),
			swapTo(21, "cobramkiii", flownCobra), cobraSeen(22))
		s := ships(t, events...)
		for _, id := range []ShipID{remoteType6, storedSidewinder} {
			if got := shipOf(t, s, id); got.Rebuy.Given || got.RebuyAsOf.Given {
				t.Errorf("ship %d: rebuy %v as of %v, want neither", id, got.Rebuy, got.RebuyAsOf)
			}
		}
	})
	t.Run("loadout_line_in_an_older_file", func(t *testing.T) {
		v := storedShipsFrom(t, track(hangar()))
		if got := shipOf(t, v.StoredShips, storedSidewinder); got.Rebuy != Some(sidewinderRebuy) || got.RebuyAsOf != Some(at(hangarMinute(1))) {
			t.Errorf("rebuy %v as of %v, want %d as of the older file's loadout line", got.Rebuy, got.RebuyAsOf, sidewinderRebuy)
		}
		if got := shipOf(t, v.StoredShips, remoteType6); got.Rebuy.Given || got.RebuyAsOf.Given {
			t.Errorf("the Type-6: rebuy %v as of %v, want neither", got.Rebuy, got.RebuyAsOf)
		}
		// The newest file alone holds no loadout of the Sidewinder.
		newest := newestOnly(hangarFiles())
		if newest.StoredShips(askedAt).Known == KnownYes {
			t.Fatal("the newest file alone holds a list; the case shows nothing")
		}
	})
	t.Run("a_rebuy_of_zero", func(t *testing.T) {
		got := storedAfter(t, sidewinderSeen(3, 0))
		if got.Rebuy != Some(int64(0)) || got.RebuyAsOf != Some(at(3)) {
			t.Errorf("rebuy %v as of %v, want 0, given, as of %v", got.Rebuy, got.RebuyAsOf, at(3))
		}
	})
}
