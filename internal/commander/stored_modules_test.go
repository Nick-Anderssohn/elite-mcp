package commander

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

// The made-up stations of the storage tests. The systems and stations are
// well-known public ones; the market ids are made up.
const (
	lincoln       = "Abraham Lincoln"
	lincolnMarket = MarketID(3000000001)
	hutton        = "Hutton Orbital"
	huttonMarket  = MarketID(3000000002)
	// unnamedMarket is a market no line of these tests names.
	unnamedMarket = MarketID(3000000099)
)

// The module codes of the storage tests: the game's own.
const (
	shieldCode = "int_shieldgenerator_size4_class5"
	weaponCode = "hpt_pulselaser_fixed_medium"
	fsdCode    = "int_hyperdrive_size5_class5"
	scoopCode  = "int_fuelscoop_size3_class5"
)

// dockedAtLincoln returns a Docked at Abraham Lincoln, in Sol.
func dockedAtLincoln(minutes int) Docked {
	return Docked{Stamp: st(minutes), System: Some("Sol"), StationName: lincoln, StationType: Some("Orbis"), MarketID: Some(lincolnMarket)}
}

// moduleList returns a list of stored modules written at Abraham Lincoln.
func moduleList(minutes int, items ...ListedModule) StoredModulesListed {
	return StoredModulesListed{Stamp: st(minutes), StationName: Some(lincoln), System: Some("Sol"), MarketID: Some(lincolnMarket), Items: items}
}

// listedAt returns a list entry of a module stored at a market, with no
// engineering and a transfer quote.
func listedAt(code string, slot int, system string, market MarketID) ListedModule {
	return ListedModule{
		Name: code, StorageSlot: Some(slot), System: Some(system), MarketID: Some(market),
		TransferCost: Some(int64(1500)), TransferTime: Some(int64(600)), Hot: Some(false),
	}
}

// listedInTransit returns a list entry of a module in transit.
func listedInTransit(code string, slot int) ListedModule {
	return ListedModule{Name: code, StorageSlot: Some(slot), InTransit: Some(true), Hot: Some(false)}
}

// engineered returns a list entry with a blueprint, grade and progress.
func engineered(l ListedModule, blueprint string, grade int, progress float64) ListedModule {
	l.Engineering = StoredEngineering{Blueprint: Some(blueprint), Level: Some(grade), Quality: Some(progress)}
	return l
}

// dockedAboard returns the events of a login aboard ship 1 with the made-up
// modules, docked at Abraham Lincoln at minute 2, followed by events.
func dockedAboard(events ...Event) []Event {
	return aboard(append([]Event{dockedAtLincoln(2)}, events...)...)
}

// noEngineeringStored is the engineering of a stored module known to have
// none.
var noEngineeringStored = FittedEngineering{Known: KnownYes, EffectKnown: KnownYes}

// storedAt returns the stored modules of a State with events applied, at
// now, and fails the test when they are not known.
func storedAt(t *testing.T, now time.Time, events ...Event) StoredModules {
	t.Helper()
	m := applied(events...).StoredModules(now)
	if m.Known != KnownYes {
		t.Fatalf("stored modules %v, want known", m.Known)
	}
	return m
}

// stored is storedAt a day after the made-up journals start.
func stored(t *testing.T, events ...Event) StoredModules {
	t.Helper()
	return storedAt(t, t0.Add(24*time.Hour), events...)
}

// codesOf returns the codes of stored modules, in order.
func codesOf(ms []StoredModule) []string {
	out := make([]string, len(ms))
	for i, m := range ms {
		out[i] = m.Code
	}
	return out
}

// only returns the one stored module, and fails the test when there is not
// exactly one.
func only(t *testing.T, m StoredModules) StoredModule {
	t.Helper()
	if len(m.Modules) != 1 {
		t.Fatalf("%d stored modules %v, want 1", len(m.Modules), codesOf(m.Modules))
	}
	return m.Modules[0]
}

// atStation is the place of a module stored at a station, not in transit.
func atStation(system string, name Opt[string], market MarketID) StoredPlace {
	return StoredPlace{Station: Station{System: Some(system), Name: name, MarketID: Some(market)}}
}

func TestStoredModuleList(t *testing.T) {
	t.Run("replaces_everything", func(t *testing.T) {
		m := stored(t, dockedAboard(
			moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket), listedAt(weaponCode, 2, "Alpha Centauri", huttonMarket)),
			ModuleStored{Stamp: st(4), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", StoredItem: shieldCode},
			StoredModulesListed{Stamp: st(5), StationName: Some(hutton), System: Some("Alpha Centauri"), MarketID: Some(huttonMarket),
				Items: []ListedModule{listedAt(scoopCode, 7, "Barnard's Star", unnamedMarket)}},
		)...)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{scoopCode}) {
			t.Errorf("stored %v, want the second list's alone", got)
		}
		if !m.ListedAt.Equal(at(5)) || m.ChangesSinceList != 0 {
			t.Errorf("listed at %v with %d changes since, want %v and 0", m.ListedAt, m.ChangesSinceList, at(5))
		}
		want := Station{System: Some("Alpha Centauri"), Name: Some(hutton), MarketID: Some(huttonMarket)}
		if m.QuotedTo != want {
			t.Errorf("quoted to %+v, want %+v", m.QuotedTo, want)
		}
		got := only(t, m)
		if got.StorageSlot != Some(7) || got.Place != atStation("Barnard's Star", Opt[string]{}, unnamedMarket) || got.Hot {
			t.Errorf("module %+v, want slot 7 in Barnard's Star, not hot", got)
		}
		if !got.InTable || got.Module.Name != "Fuel Scoop" || got.Module.Class != 3 || got.Module.Rating != "A" {
			t.Errorf("module %+v, want the table's 3A Fuel Scoop", got.Module)
		}
		if !reflect.DeepEqual(got.Engineering, noEngineeringStored) {
			t.Errorf("engineering %+v, want none, known", got.Engineering)
		}
	})
	t.Run("engineered_entry", func(t *testing.T) {
		got := only(t, stored(t, dockedAboard(moduleList(3, engineered(listedAt(fsdCode, 1, "Sol", lincolnMarket), "FSD_LongRange", 5, 1)))...))
		want := FittedEngineering{Known: KnownYes, Blueprint: Some("FSD_LongRange"), Grade: Some(5), Progress: Some(1.0), EffectKnown: NotKnownSinceAChange}
		if !reflect.DeepEqual(got.Engineering, want) {
			t.Errorf("engineering %+v, want %+v: a list states no effect", got.Engineering, want)
		}
	})
	t.Run("in_transit_keeps_its_arrival", func(t *testing.T) {
		events := dockedAboard(
			moduleList(3, listedAt(shieldCode, 2, "Alpha Centauri", huttonMarket)),
			StoredModuleFetched{Stamp: st(10), StorageSlot: 2, StoredItem: shieldCode, TransferTime: Some(int64(3600))},
			moduleList(20, listedInTransit(shieldCode, 2)),
		)
		arrival := at(10).Add(time.Hour)
		got := only(t, storedAt(t, at(30), events...))
		if !got.Place.InTransit || got.Place.ArrivesAt != Some(arrival) {
			t.Errorf("place %+v, want in transit, arriving at %v", got.Place, arrival)
		}
		got = only(t, storedAt(t, arrival.Add(time.Second), events...))
		if got.Place != atStation("Sol", Some(lincoln), lincolnMarket) {
			t.Errorf("place after the arrival %+v, want Abraham Lincoln, where it was sent", got.Place)
		}
		// Matched on code as well as slot: another module of that slot does
		// not take the arrival.
		events[len(events)-1] = moduleList(20, listedInTransit(weaponCode, 2))
		if got := only(t, storedAt(t, at(30), events...)); got.Place.ArrivesAt.Given {
			t.Errorf("place %+v, want no arrival for a module of another code", got.Place)
		}
	})
	t.Run("in_transit_with_no_fetch_held", func(t *testing.T) {
		got := only(t, storedAt(t, at(60*24*1000), dockedAboard(moduleList(3, listedInTransit(shieldCode, 2)))...))
		if !got.Place.InTransit || got.Place.ArrivesAt.Given || got.Place.Station != (Station{}) {
			t.Errorf("place %+v, want in transit, with no arrival and no place, however late", got.Place)
		}
		if got.TransferCost.Given || got.TransferTime.Given {
			t.Errorf("transfer %v %v, want none for a module in transit", got.TransferCost, got.TransferTime)
		}
	})
}

func TestStoredModuleLines(t *testing.T) {
	list := moduleList(3, listedAt(weaponCode, 1, "Alpha Centauri", huttonMarket))
	// changed returns the stored modules after events, which follow a login
	// docked at Abraham Lincoln and the list.
	changed := func(t *testing.T, events ...Event) StoredModules {
		t.Helper()
		return stored(t, dockedAboard(append([]Event{list}, events...)...)...)
	}
	// added returns the module a line added beside the listed one.
	added := func(t *testing.T, m StoredModules) StoredModule {
		t.Helper()
		var out []StoredModule
		for _, s := range m.Modules {
			if !s.StorageSlot.Given {
				out = append(out, s)
			}
		}
		if len(out) != 1 {
			t.Fatalf("%d modules added %v, want 1", len(out), codesOf(out))
		}
		return out[0]
	}
	here := atStation("Sol", Some(lincoln), lincolnMarket)

	t.Run("store", func(t *testing.T) {
		m := changed(t, ModuleStored{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", StoredItem: "$int_ShieldGenerator_Size4_Class5_name;", Hot: Some(true)})
		got := added(t, m)
		if got.Code != shieldCode || got.Place != here || !got.Hot || got.TransferCost.Given || got.TransferTime.Given {
			t.Errorf("module %+v, want the shield generator at Abraham Lincoln, hot, with no transfer quote", got)
		}
		if len(m.Modules) != 2 || m.ChangesSinceList != 1 {
			t.Errorf("%d modules, %d changes; want 2 and 1", len(m.Modules), m.ChangesSinceList)
		}
	})
	t.Run("mass_store", func(t *testing.T) {
		m := changed(t, ModulesStored{Stamp: st(5), MarketID: Some(lincolnMarket), Items: []MassStoredModule{
			{Slot: "Slot01_Size4", Name: shieldCode},
			{Slot: "MediumHardpoint1", Name: weaponCode, Hot: Some(true)},
		}})
		if got := codesOf(m.Modules); len(got) != 3 || m.ChangesSinceList != 1 {
			t.Fatalf("stored %v with %d changes, want the listed one and two more after one line", got, m.ChangesSinceList)
		}
		for _, s := range m.Modules {
			if !s.StorageSlot.Given && s.Place != here {
				t.Errorf("module %s at %+v, want Abraham Lincoln", s.Code, s.Place)
			}
			if !s.StorageSlot.Given && s.Code == weaponCode && !s.Hot {
				t.Errorf("weapon %+v, want hot, as its item says", s)
			}
		}
	})
	t.Run("purchase_that_stores_the_old_module", func(t *testing.T) {
		events := dockedAboard(list, ModuleBought{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4",
			BuyItem: "int_shieldgenerator_size4_class3_fast", StoredItem: Some(shieldCode)})
		got := added(t, stored(t, events...))
		if got.Code != shieldCode || got.Place != here || !reflect.DeepEqual(got.Engineering, noEngineeringStored) {
			t.Errorf("module %+v, want the shield generator that was in the slot, at Abraham Lincoln, with no engineering", got)
		}
		// The loadout is still patched.
		if f := slotIn(t, applied(events...).CurrentLoadout(), "Slot01_Size4"); f.Code != "int_shieldgenerator_size4_class3_fast" {
			t.Errorf("slot holds %s, want the module bought", f.Code)
		}
		// A purchase that names no stored module stores nothing.
		m := changed(t, ModuleBought{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", BuyItem: shieldCode, SellItem: Some(shieldCode)})
		if len(m.Modules) != 1 || m.ChangesSinceList != 0 {
			t.Errorf("stored %v with %d changes, want the list alone", codesOf(m.Modules), m.ChangesSinceList)
		}
	})
	t.Run("purchase_into_storage", func(t *testing.T) {
		got := added(t, changed(t, ModuleBoughtIntoStorage{Stamp: st(5), BuyItem: "$int_fuelscoop_size3_class5_name;", MarketID: Some(lincolnMarket)}))
		if got.Code != scoopCode || got.Place != here || got.Hot || !reflect.DeepEqual(got.Engineering, noEngineeringStored) {
			t.Errorf("module %+v, want a fuel scoop at Abraham Lincoln with no engineering", got)
		}
	})
	t.Run("retrieve", func(t *testing.T) {
		m := stored(t, dockedAboard(
			moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket), listedAt(weaponCode, 2, "Alpha Centauri", huttonMarket)),
			ModuleRetrieved{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot02_Size4", RetrievedItem: "$int_shieldgenerator_size4_class5_name;"},
		)...)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{weaponCode}) || m.ChangesSinceList != 1 {
			t.Errorf("stored %v with %d changes, want the weapon alone after 1", got, m.ChangesSinceList)
		}
	})
	t.Run("retrieve_that_stores_the_replaced_module", func(t *testing.T) {
		m := stored(t, dockedAboard(
			moduleList(3, listedAt("hpt_pulselaser_gimbal_medium", 1, "Sol", lincolnMarket)),
			ModuleRetrieved{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "MediumHardpoint1",
				RetrievedItem: "hpt_pulselaser_gimbal_medium", SwapOutItem: Some(weaponCode)},
		)...)
		got := only(t, m)
		if got.Code != weaponCode || got.Place != here || got.StorageSlot.Given {
			t.Errorf("module %+v, want the fixed pulse laser that was in the slot, at Abraham Lincoln", got)
		}
		// A retrieval into an empty slot stores nothing.
		m = stored(t, dockedAboard(
			moduleList(3, listedAt("hpt_pulselaser_gimbal_medium", 1, "Sol", lincolnMarket)),
			ModuleRetrieved{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "MediumHardpoint2",
				RetrievedItem: "hpt_pulselaser_gimbal_medium", SwapOutItem: Some(EmptyItem)},
		)...)
		if len(m.Modules) != 0 {
			t.Errorf("stored %v, want nothing", codesOf(m.Modules))
		}
	})
	t.Run("remote_sale_by_slot", func(t *testing.T) {
		m := stored(t, dockedAboard(
			moduleList(3, listedAt(weaponCode, 1, "Alpha Centauri", huttonMarket), listedAt(weaponCode, 2, "Alpha Centauri", huttonMarket)),
			StoredModuleSold{Stamp: st(5), StorageSlot: 2, SellItem: weaponCode},
		)...)
		if got := only(t, m); got.StorageSlot != Some(1) || m.ChangesSinceList != 1 {
			t.Errorf("left slot %v after %d changes, want slot 1 after 1", got.StorageSlot, m.ChangesSinceList)
		}
	})
	t.Run("remote_sale_by_code", func(t *testing.T) {
		m := changed(t,
			ModuleStored{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", StoredItem: shieldCode},
			StoredModuleSold{Stamp: st(6), StorageSlot: 9, SellItem: "$int_shieldgenerator_size4_class5_name;"},
		)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{weaponCode}) {
			t.Errorf("stored %v, want the listed weapon alone: the shield generator stored since was sold", got)
		}
		// A slot no module has, and a code no module stored since has:
		// nothing is sold.
		m = changed(t, StoredModuleSold{Stamp: st(6), StorageSlot: 9, SellItem: weaponCode})
		if len(m.Modules) != 1 {
			t.Errorf("stored %v, want the listed weapon still: it has a slot, and not the line's", codesOf(m.Modules))
		}
	})
	t.Run("fetch", func(t *testing.T) {
		m := storedAt(t, at(6), dockedAboard(list, StoredModuleFetched{Stamp: st(5), StorageSlot: 1, StoredItem: weaponCode, TransferTime: Some(int64(600))})...)
		got := only(t, m)
		want := StoredPlace{InTransit: true, ArrivesAt: Some(at(15)), Station: Station{System: Some("Sol"), Name: Some(lincoln), MarketID: Some(lincolnMarket)}}
		if got.Place != want || got.TransferCost.Given || got.TransferTime.Given || m.ChangesSinceList != 1 {
			t.Errorf("module %+v after %d changes, want in transit to Abraham Lincoln, with no transfer quote, after 1", got, m.ChangesSinceList)
		}
	})
	before := changed(t)
	for name, e := range map[string]Event{
		"roll_changes_nothing": ModuleEngineered{Stamp: st(5), Slot: "FrameShiftDrive", Module: fsdCode,
			Engineering: Engineering{BlueprintName: Some("FSD_LongRange"), Level: Some(5), Quality: Some(0.1)}},
		"slot_swap_changes_nothing":        ModulesSwapped{Stamp: st(5), FromSlot: "MediumHardpoint1", ToSlot: "MediumHardpoint2", FromItem: Some(weaponCode), ToItem: Some(EmptyItem)},
		"sale_from_a_slot_changes_nothing": ModuleSold{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", SellItem: Some(shieldCode)},
	} {
		t.Run(name, func(t *testing.T) {
			if got := changed(t, e); !reflect.DeepEqual(got, before) {
				t.Errorf("stored modules %+v, want %+v", got, before)
			}
		})
	}
}

func TestRetrievalAmongAlikeModules(t *testing.T) {
	// leftSlots returns the storage slots of the listed modules left, in
	// order.
	leftSlots := func(m StoredModules) []int {
		var left []int
		for _, s := range m.Modules {
			if s.StorageSlot.Given {
				left = append(left, s.StorageSlot.Value)
			}
		}
		slices.Sort(left)
		return left
	}
	t.Run("matching_progress", func(t *testing.T) {
		// Two drives of one code and one blueprint, at different progress, at
		// the player's station; a third, at the progress retrieved, elsewhere.
		list := moduleList(3,
			engineered(listedAt(fsdCode, 1, "Sol", lincolnMarket), "FSD_LongRange", 5, 0.3),
			engineered(listedAt(fsdCode, 2, "Sol", lincolnMarket), "FSD_LongRange", 5, 0.8),
			engineered(listedAt(fsdCode, 3, "Alpha Centauri", huttonMarket), "FSD_LongRange", 5, 0.8),
		)
		for _, c := range []struct {
			progress float64
			left     []int
		}{{0.8, []int{1, 3}}, {0.3, []int{2, 3}}} {
			m := stored(t, dockedAboard(list, ModuleRetrieved{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "FrameShiftDrive", RetrievedItem: fsdCode,
				Engineering: StoredEngineering{Blueprint: Some("FSD_LongRange"), Level: Some(5), Quality: Some(c.progress)}})...)
			if left := leftSlots(m); !slices.Equal(left, c.left) {
				t.Errorf("retrieving the drive at progress %v left the slots %v, want %v", c.progress, left, c.left)
			}
		}
	})
	t.Run("not_one_in_transit", func(t *testing.T) {
		// Two plain shield generators at the player's station; the first in
		// the list is sent for there, arriving an hour after the fetch. A
		// retrieval before it arrives takes the other one; a retrieval after
		// it arrives takes the first in the list.
		list := moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket), listedAt(shieldCode, 2, "Sol", lincolnMarket))
		fetch := StoredModuleFetched{Stamp: st(5), StorageSlot: 1, StoredItem: shieldCode, TransferTime: Some(int64(3600))}
		retrieve := func(minutes int) ModuleRetrieved {
			return ModuleRetrieved{Stamp: st(minutes), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", RetrievedItem: shieldCode}
		}
		if left := leftSlots(stored(t, dockedAboard(list, fetch, retrieve(6))...)); !slices.Equal(left, []int{1}) {
			t.Errorf("a retrieval while slot 1 is in transit left the slots %v, want [1]", left)
		}
		if left := leftSlots(stored(t, dockedAboard(list, fetch, retrieve(66))...)); !slices.Equal(left, []int{2}) {
			t.Errorf("a retrieval after slot 1 arrived left the slots %v, want [2]", left)
		}
	})
	t.Run("no_market_known", func(t *testing.T) {
		// The player is not docked and the line names no market: a module of
		// that code at any station is taken, and no other.
		m := stored(t, aboard(
			moduleList(3, listedAt(shieldCode, 1, "Alpha Centauri", huttonMarket), listedAt(shieldCode, 2, "Sol", lincolnMarket),
				listedAt(weaponCode, 3, "Sol", lincolnMarket)),
			ModuleRetrieved{Stamp: st(5), Slot: "Slot01_Size4", RetrievedItem: shieldCode},
		)...)
		var shields int
		for _, s := range m.Modules {
			if s.Code == shieldCode {
				shields++
			}
		}
		if len(m.Modules) != 2 || shields != 1 || m.ChangesSinceList != 1 {
			t.Errorf("stored %v with %d changes, want one shield generator and the weapon after 1", codesOf(m.Modules), m.ChangesSinceList)
		}
	})
	t.Run("no_engineering_matches", func(t *testing.T) {
		// Two plain shield generators at the player's station, listed with
		// the higher storage slot first, and a retrieval of one with a
		// blueprint neither has: the first in the list is taken.
		m := stored(t, dockedAboard(
			moduleList(3, listedAt(shieldCode, 5, "Sol", lincolnMarket), listedAt(shieldCode, 4, "Sol", lincolnMarket)),
			ModuleRetrieved{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", RetrievedItem: shieldCode,
				Engineering: StoredEngineering{Blueprint: Some("ShieldGenerator_Reinforced"), Level: Some(3), Quality: Some(0.5)}},
		)...)
		if left := leftSlots(m); !slices.Equal(left, []int{4}) {
			t.Errorf("left the slots %v, want [4]: the first in the list is taken", left)
		}
	})
}

func TestModuleOfARedeemedShip(t *testing.T) {
	// A ship redeemed, swapped to, and its first loadout line, with a shield
	// generator it came with.
	redeemedShip := func(events ...Event) []Event {
		return dockedAboard(append([]Event{
			moduleList(3),
			ShipRedeemed{Stamp: st(4), TypeCode: "eagle", ShipID: 5},
			ShipSwitched{Stamp: st(5), TypeCode: "eagle", ShipID: 5, StoreShipID: Some(ShipID(1)), MarketID: Some(lincolnMarket)},
			seen(6, 5, plain("Slot01_Size4", shieldCode), plain("PowerPlant", "int_powerplant_size2_class1")),
		}, events...)...)
	}
	retrieve := func(minutes int, swapOut string) ModuleRetrieved {
		return ModuleRetrieved{Stamp: st(minutes), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", RetrievedItem: "int_shieldgenerator_size4_class3_fast",
			SwapOutItem: Some(swapOut), ShipID: Some(ShipID(5))}
	}
	t.Run("original_module_is_discarded", func(t *testing.T) {
		if m := stored(t, redeemedShip(retrieve(7, shieldCode))...); len(m.Modules) != 0 {
			t.Errorf("stored %v, want nothing: the module came with the redeemed ship", codesOf(m.Modules))
		}
		// A purchase that names it stores it all the same.
		m := stored(t, redeemedShip(ModuleBought{Stamp: st(7), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", BuyItem: "int_shieldgenerator_size4_class3_fast",
			StoredItem: Some(shieldCode), ShipID: Some(ShipID(5))})...)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{shieldCode}) {
			t.Errorf("stored %v, want the shield generator the purchase stored", got)
		}
		// A later loadout line of the ship does not make its modules original
		// again.
		m = stored(t, redeemedShip(
			ModuleBought{Stamp: st(7), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", BuyItem: weaponCode, ShipID: Some(ShipID(5))},
			seen(8, 5, plain("Slot01_Size4", shieldCode)),
			retrieve(9, shieldCode),
		)...)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{shieldCode}) {
			t.Errorf("stored %v, want the shield generator: only the first loadout's modules came with the ship", got)
		}
	})
	t.Run("module_fitted_later_is_stored", func(t *testing.T) {
		m := stored(t, redeemedShip(
			ModuleBought{Stamp: st(7), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", BuyItem: shieldCode, SellItem: Some(shieldCode), ShipID: Some(ShipID(5))},
			retrieve(8, shieldCode),
		)...)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{shieldCode}) {
			t.Errorf("stored %v, want the shield generator fitted after the ship came", got)
		}
		// A module of another ship is stored when a retrieval replaces it.
		m = stored(t, dockedAboard(moduleList(3), ModuleRetrieved{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4",
			RetrievedItem: "int_shieldgenerator_size4_class3_fast", SwapOutItem: Some(shieldCode)})...)
		if got := codesOf(m.Modules); !slices.Equal(got, []string{shieldCode}) {
			t.Errorf("stored %v, want the shield generator of a ship not redeemed", got)
		}
	})
}

func TestFetchedModuleArrival(t *testing.T) {
	events := dockedAboard(
		moduleList(3, listedAt(weaponCode, 1, "Alpha Centauri", huttonMarket)),
		StoredModuleFetched{Stamp: st(10), StorageSlot: 1, StoredItem: weaponCode, TransferTime: Some(int64(600))},
	)
	arrival := at(20)
	inTransit := StoredPlace{InTransit: true, ArrivesAt: Some(arrival), Station: Station{System: Some("Sol"), Name: Some(lincoln), MarketID: Some(lincolnMarket)}}
	for _, c := range []struct {
		name string
		now  time.Time
		want StoredPlace
	}{
		{"the_second_before", arrival.Add(-time.Second), inTransit},
		{"the_very_second", arrival, inTransit},
		{"the_second_after", arrival.Add(time.Second), atStation("Sol", Some(lincoln), lincolnMarket)},
	} {
		t.Run(c.name, func(t *testing.T) {
			if got := only(t, storedAt(t, c.now, events...)); got.Place != c.want {
				t.Errorf("place %+v, want %+v", got.Place, c.want)
			}
		})
	}
	// The destination is where the player was when the line was written,
	// not where they are now.
	later := append(slices.Clone(events), Undocked{Stamp: st(11)}, jumped(12, "Achenar"))
	if got := only(t, storedAt(t, arrival.Add(time.Second), later...)); got.Place != atStation("Sol", Some(lincoln), lincolnMarket) {
		t.Errorf("place %+v after the player left, want Abraham Lincoln", got.Place)
	}
}

func TestStoredModuleEngineering(t *testing.T) {
	// The drive of the made-up loadout: FSD_LongRange grade 4 at 0.5, with
	// Mass Manager.
	slotHeld := FittedEngineering{
		Known: KnownYes, Engineer: Some(felicity), EngineerID: Some(felicityID), BlueprintID: Some(fsdLongRangeG4),
		Blueprint: Some("FSD_LongRange"), Grade: Some(4), Progress: Some(0.5),
		EffectKnown: KnownYes, Effect: Some("special_fsd_heavy"), EffectName: Some("Mass Manager"),
	}
	storeDrive := func(minutes int, ship Opt[ShipID]) ModuleStored {
		return ModuleStored{Stamp: st(minutes), MarketID: Some(lincolnMarket), Slot: "FrameShiftDrive", StoredItem: fsdCode, ShipID: ship,
			Engineering:     StoredEngineering{Blueprint: Some("FSD_LongRange"), Level: Some(4), Quality: Some(0.5)},
			ReplacementItem: Some("int_hyperdrive_size5_class1")}
	}
	t.Run("from_a_store_line", func(t *testing.T) {
		// The slot is held: the stored module takes its engineering, the
		// effect among it, with no modified values.
		got := only(t, stored(t, dockedAboard(moduleList(3), storeDrive(5, Opt[ShipID]{}))...))
		if !reflect.DeepEqual(got.Engineering, slotHeld) {
			t.Errorf("engineering %+v\nwant %+v", got.Engineering, slotHeld)
		}
		// No loadout held shows the module: the line's blueprint, grade and
		// progress, and an effect not known.
		got = only(t, stored(t, dockedAboard(moduleList(3), storeDrive(5, Some(ShipID(9))))...))
		want := FittedEngineering{Known: KnownYes, Blueprint: Some("FSD_LongRange"), Grade: Some(4), Progress: Some(0.5), EffectKnown: NotKnownSinceAChange}
		if !reflect.DeepEqual(got.Engineering, want) {
			t.Errorf("engineering of a slot not held %+v\nwant %+v", got.Engineering, want)
		}
	})
	t.Run("from_a_purchase_that_stores", func(t *testing.T) {
		got := only(t, stored(t, dockedAboard(moduleList(3), ModuleBought{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "FrameShiftDrive",
			BuyItem: "int_hyperdrive_size5_class1", StoredItem: Some(fsdCode)})...))
		if !reflect.DeepEqual(got.Engineering, slotHeld) {
			t.Errorf("engineering %+v\nwant %+v", got.Engineering, slotHeld)
		}
		// No loadout held shows the module, and the line gives none: not
		// known.
		got = only(t, stored(t, dockedAboard(moduleList(3), ModuleBought{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "FrameShiftDrive",
			BuyItem: "int_hyperdrive_size5_class1", StoredItem: Some(fsdCode), ShipID: Some(ShipID(9))})...))
		if got.Engineering.Known != NotKnownSinceAChange || got.Engineering.Blueprint.Given {
			t.Errorf("engineering %+v, want not known", got.Engineering)
		}
	})
	t.Run("after_a_roll_on_the_slot", func(t *testing.T) {
		got := only(t, stored(t, dockedAboard(moduleList(3),
			ModuleEngineered{Stamp: st(4), Slot: "FrameShiftDrive", Module: fsdCode, Engineering: Engineering{
				BlueprintID: Some(fsdLongRangeG5), BlueprintName: Some("FSD_LongRange"), Level: Some(5), Quality: Some(0.2),
				ExperimentalEffect: Some("special_fsd_lightweight"), ExperimentalEffectName: Some("Stripped Down"),
			}},
			storeDrive(5, Opt[ShipID]{}),
		)...))
		e := got.Engineering
		if e.Known != KnownYes || e.Grade != Some(5) || e.Progress != Some(0.2) || e.BlueprintID != Some(fsdLongRangeG5) ||
			e.EffectKnown != KnownYes || e.Effect != Some("special_fsd_lightweight") || e.Values != nil {
			t.Errorf("engineering %+v, want the roll's grade 5 at 0.2 with Stripped Down, and no modified values", e)
		}
	})
	t.Run("slot_engineering_not_known", func(t *testing.T) {
		// A drive bought: its engineering is not known, so the stored
		// module's is not known either, whatever the store line says.
		m := stored(t, dockedAboard(moduleList(3),
			ModuleBought{Stamp: st(4), MarketID: Some(lincolnMarket), Slot: "FrameShiftDrive", BuyItem: fsdCode, SellItem: Some(fsdCode)},
			storeDrive(5, Opt[ShipID]{}),
		)...)
		got := only(t, m)
		if got.Engineering.Known != NotKnownSinceAChange || got.Engineering.Blueprint.Given || got.Engineering.EffectKnown != NotKnownSinceAChange {
			t.Errorf("engineering %+v, want not known", got.Engineering)
		}
		if w := StoredModuleWarnings(m.Modules); !slices.Contains(w, Warning{Kind: WarnStoredEngineeringNotKnown, Count: 1}) {
			t.Errorf("warnings %v, want one stored module whose engineering is not known", w)
		}
		// A module retrieved has its blueprint, grade and progress, and its
		// effect is not known: stored again, it is the same.
		got = only(t, stored(t, dockedAboard(moduleList(3, engineered(listedAt(fsdCode, 1, "Sol", lincolnMarket), "FSD_LongRange", 5, 1)),
			ModuleRetrieved{Stamp: st(4), MarketID: Some(lincolnMarket), Slot: "FrameShiftDrive", RetrievedItem: fsdCode,
				Engineering: StoredEngineering{Blueprint: Some("FSD_LongRange"), Level: Some(5), Quality: Some(1.0)}},
			storeDrive(5, Opt[ShipID]{}),
		)...))
		want := FittedEngineering{Known: KnownYes, Blueprint: Some("FSD_LongRange"), Grade: Some(5), Progress: Some(1.0), EffectKnown: NotKnownSinceAChange}
		if !reflect.DeepEqual(got.Engineering, want) {
			t.Errorf("engineering of a drive retrieved and stored again %+v\nwant %+v", got.Engineering, want)
		}
	})
}

func TestStorageIsKeptByCommander(t *testing.T) {
	s := applied(append(dockedAboard(moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket))),
		login(10, other, otherFID), loadedShip(10, other, otherFID, 1),
		moduleList(11, listedAt(weaponCode, 1, "Sol", lincolnMarket)),
		ModuleBoughtIntoStorage{Stamp: st(12), BuyItem: scoopCode, MarketID: Some(lincolnMarket)},
		login(20, pilot, pilotFID),
	)...)
	if got := codesOf(s.StoredModules(at(21)).Modules); !slices.Equal(got, []string{shieldCode}) {
		t.Errorf("the pilot's stored modules %v, want their own list's", got)
	}
	s.Apply(login(30, other, otherFID))
	if got := codesOf(s.StoredModules(at(31)).Modules); len(got) != 2 {
		t.Errorf("the other pilot's stored modules %v, want their list's and their purchase", got)
	}
	// A commander with no list held has none known, whoever else has one.
	s.Apply(login(40, "Third Pilot", "F0000003"))
	if m := s.StoredModules(at(41)); m.Known != NotInJournals {
		t.Errorf("a third pilot's stored modules %v, want %v", m.Known, NotInJournals)
	}

	// The stored ships, the same way.
	s = applied(append(dockedAboard(shipList(3, []ListedShip{aspHere()})),
		login(10, other, otherFID), loadedShip(10, other, otherFID, 1),
		shipList(11, nil, type6At("Alpha Centauri", huttonMarket)),
		ShipRedeemed{Stamp: st(12), TypeCode: "eagle", ShipID: 6},
		login(20, pilot, pilotFID),
	)...)
	if got := shipIDsOf(s.StoredShips(at(21)).Ships); !slices.Equal(got, []ShipID{3}) {
		t.Errorf("the pilot's stored ships %v, want their own list's", got)
	}
	s.Apply(login(30, other, otherFID))
	if got := shipIDsOf(s.StoredShips(at(31)).Ships); !slices.Equal(slices.Sorted(slices.Values(got)), []ShipID{4, 6}) {
		t.Errorf("the other pilot's stored ships %v, want their list's and their redeemed ship", got)
	}
	s.Apply(login(40, "Third Pilot", "F0000003"))
	if sh := s.StoredShips(at(41)); sh.Known != NotInJournals {
		t.Errorf("a third pilot's stored ships %v, want %v", sh.Known, NotInJournals)
	}
}

func TestStationNamesByMarketID(t *testing.T) {
	t.Run("from_a_docking", func(t *testing.T) {
		s := applied(dockedAboard(moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket)))...)
		if got := s.StationName(lincolnMarket); got != Some(lincoln) {
			t.Errorf("StationName = %v, want %q from the docking", got, lincoln)
		}
		// A login while docked names its station too.
		s = applied(login(0, pilot, pilotFID), Located{Stamp: st(1), System: "Alpha Centauri", Docked: Some(true),
			StationName: Some(hutton), MarketID: Some(huttonMarket)}, moduleList(3, listedAt(shieldCode, 1, "Alpha Centauri", huttonMarket)))
		if got := only(t, s.StoredModules(at(4))); got.Place != atStation("Alpha Centauri", Some(hutton), huttonMarket) {
			t.Errorf("place %+v, want Hutton Orbital, named by the login", got.Place)
		}
	})
	t.Run("from_a_list", func(t *testing.T) {
		s := applied(aboard(StoredModulesListed{Stamp: st(3), StationName: Some(hutton), System: Some("Alpha Centauri"), MarketID: Some(huttonMarket),
			Items: []ListedModule{listedAt(shieldCode, 1, "Alpha Centauri", huttonMarket)}})...)
		if got := only(t, s.StoredModules(at(4))); got.Place != atStation("Alpha Centauri", Some(hutton), huttonMarket) {
			t.Errorf("place %+v, want Hutton Orbital, named by the list's head", got.Place)
		}
	})
	t.Run("never_named", func(t *testing.T) {
		m := stored(t, dockedAboard(moduleList(3, listedAt(scoopCode, 1, "Barnard's Star", unnamedMarket)))...)
		got := only(t, m)
		if got.Place != atStation("Barnard's Star", Opt[string]{}, unnamedMarket) {
			t.Errorf("place %+v, want Barnard's Star with no station name", got.Place)
		}
		if w := StoredModuleWarnings(m.Modules); !reflect.DeepEqual(w, []Warning{{Kind: WarnStationNotNamed, Count: 1}}) {
			t.Errorf("warnings %v, want one module at a station not named", w)
		}
		if got := applied(dockedAboard()...).StationName(unnamedMarket); got.Given {
			t.Errorf("StationName = %v, want not given", got)
		}
		// A stored ship there is shown by its system alone too.
		s := ships(t, dockedAboard(shipList(3, nil, type6At("Barnard's Star", unnamedMarket)))...)
		if got := shipOf(t, s, 4); got.Place != atStation("Barnard's Star", Opt[string]{}, unnamedMarket) {
			t.Errorf("ship's place %+v, want Barnard's Star with no station name", got.Place)
		}
	})
}

func TestTransferQuotes(t *testing.T) {
	t.Run("from_the_list", func(t *testing.T) {
		m := stored(t, dockedAboard(moduleList(3, listedAt(weaponCode, 1, "Alpha Centauri", huttonMarket)))...)
		got := only(t, m)
		if got.TransferCost != Some(int64(1500)) || got.TransferTime != Some(int64(600)) {
			t.Errorf("transfer %v %v, want the list's 1500 and 600", got.TransferCost, got.TransferTime)
		}
		if want := (Station{System: Some("Sol"), Name: Some(lincoln), MarketID: Some(lincolnMarket)}); m.QuotedTo != want {
			t.Errorf("quoted to %+v, want %+v, where the list was written", m.QuotedTo, want)
		}
		// A stored ship: the list's price and time, to where it was written,
		// even after the player has left.
		s := ships(t, dockedAboard(shipList(3, nil, type6At("Alpha Centauri", huttonMarket)), Undocked{Stamp: st(4)}, jumped(5, "Achenar"))...)
		if got := shipOf(t, s, 4); got.TransferCost != Some(int64(12345)) || got.TransferTime != Some(int64(600)) {
			t.Errorf("ship transfer %v %v, want the list's 12345 and 600", got.TransferCost, got.TransferTime)
		}
		if want := (Station{System: Some("Sol"), Name: Some(lincoln), MarketID: Some(lincolnMarket)}); s.QuotedTo != want {
			t.Errorf("ships quoted to %+v, want %+v, where the list was written", s.QuotedTo, want)
		}
	})
	t.Run("stored_since_the_list", func(t *testing.T) {
		m := stored(t, dockedAboard(moduleList(3), ModuleBoughtIntoStorage{Stamp: st(4), BuyItem: scoopCode, MarketID: Some(lincolnMarket)})...)
		if got := only(t, m); got.TransferCost.Given || got.TransferTime.Given {
			t.Errorf("transfer %v %v, want none for a module stored since the list", got.TransferCost, got.TransferTime)
		}
		// A ship stored since the list, by a swap, and one redeemed since.
		s := ships(t, dockedAboard(shipList(3, []ListedShip{aspHere()}), swapTo(4, "asp", 3), ShipRedeemed{Stamp: st(5), TypeCode: "eagle", ShipID: 6})...)
		for _, id := range []ShipID{1, 6} {
			if got := shipOf(t, s, id); got.TransferCost.Given || got.TransferTime.Given {
				t.Errorf("ship %d transfer %v %v, want none for a ship stored since the list", id, got.TransferCost, got.TransferTime)
			}
		}
	})
}

func TestStoredModulesOrder(t *testing.T) {
	m := storedAt(t, at(6), dockedAboard(
		moduleList(3,
			listedInTransit(weaponCode, 1),
			listedAt(scoopCode, 2, "Sol", lincolnMarket),
			listedAt(shieldCode, 3, "Alpha Centauri", huttonMarket),
			listedAt(fsdCode, 4, "Sol", lincolnMarket),
		),
	)...)
	want := []string{shieldCode, fsdCode, scoopCode, weaponCode}
	if got := codesOf(m.Modules); !slices.Equal(got, want) {
		t.Errorf("order %v, want %v: by system, station and name, in transit last", got, want)
	}
}

func TestStoredModuleWarnings(t *testing.T) {
	m := stored(t, dockedAboard(moduleList(3,
		listedAt("int_madeupmodule_size1_class1", 1, "Sol", lincolnMarket),
		listedAt(scoopCode, 2, "Barnard's Star", unnamedMarket),
		listedInTransit(weaponCode, 3),
	))...)
	want := []Warning{{Kind: WarnModuleNotInTable, Count: 1}, {Kind: WarnStationNotNamed, Count: 1}}
	if w := StoredModuleWarnings(m.Modules); !reflect.DeepEqual(w, want) {
		t.Errorf("warnings %v, want %v", w, want)
	}
	if w := StoredModuleWarnings(nil); w != nil {
		t.Errorf("warnings of nothing shown %v, want none", w)
	}
}

func needStoredModuleListTest(t *testing.T) {
	for name, h := range map[string][]Batch{
		"a list":                  held(file(0, login(0, pilot, pilotFID), moduleList(1))),
		"a list in an older file": held(file(0, login(0, pilot, pilotFID), moduleList(1)), file(1, login(1440, pilot, pilotFID))),
		"a list, then another commander's session": held(file(0, login(0, pilot, pilotFID), moduleList(1),
			login(2, other, otherFID), login(3, pilot, pilotFID))),
	} {
		if !found(needStoredModuleList, h) {
			t.Errorf("%s did not meet the need", name)
		}
	}
	for name, h := range map[string][]Batch{
		"no list": held(file(0, login(0, pilot, pilotFID),
			ModuleBoughtIntoStorage{Stamp: st(1), BuyItem: scoopCode, MarketID: Some(lincolnMarket)})),
		"a list before any login":  held(file(0, moduleList(0), login(1, pilot, pilotFID))),
		"another commander's list": held(file(0, login(0, other, otherFID), moduleList(1), login(2, pilot, pilotFID))),
		"a list in a Legacy file": held(legacyFile(0, login(0, pilot, pilotFID), moduleList(1)),
			file(1, login(1440, pilot, pilotFID))),
		"a list of stored ships": held(file(0, login(0, pilot, pilotFID), StoredShipsListed{Stamp: st(1)})),
	} {
		if found(needStoredModuleList, h) {
			t.Errorf("%s met the need", name)
		}
	}
}

// storedModulesFrom asks a Tracker for StoredModules and fails the test on
// an error.
func storedModulesFrom(t *testing.T, tr *Tracker) StoredModulesView {
	t.Helper()
	v, err := tr.StoredModules(t.Context())
	if err != nil {
		t.Fatalf("StoredModules: %v", err)
	}
	return v
}

func walkStoredModulesInAnOlderFile(t *testing.T) {
	src := source(
		file(-30, dockedAboard(moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket)))...),
		file(-1, session(-1440, pilot, pilotFID, "Sol", 1000)...),
		file(0, append(session(0, pilot, pilotFID, "Sol", 1000),
			dockedAtLincoln(5),
			ModuleBoughtIntoStorage{Stamp: st(6), BuyItem: scoopCode, MarketID: Some(lincolnMarket)})...),
	)
	v := storedModulesFrom(t, track(src))
	m := v.StoredModules
	if m.Known != KnownYes || !m.ListedAt.Equal(at(3)) {
		t.Fatalf("stored modules %v listed at %v, want the older file's list", m.Known, m.ListedAt)
	}
	if got := codesOf(m.Modules); !slices.Equal(got, []string{scoopCode, shieldCode}) || m.ChangesSinceList != 1 {
		t.Errorf("stored %v with %d changes, want the list's and the purchase since, after 1", got, m.ChangesSinceList)
	}
	// The walk reads every file inside the look-back, so it asks for one more
	// after the oldest and is told there is none.
	if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
		t.Errorf("%d files walked after %d Older calls, want 3 and 3", v.Counts.FilesWalked, src.olderCalls)
	}
}

func walkNoListInsideTheLookBack(t *testing.T) {
	src := source(
		file(-181, dockedAboard(moduleList(3, listedAt(shieldCode, 1, "Sol", lincolnMarket)))...),
		file(-10, session(-10*1440, pilot, pilotFID, "Sol", 1000)...),
		file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
	)
	tr := track(src)
	v := storedModulesFrom(t, tr)
	if v.StoredModules.Known != BeyondLookBack || len(v.StoredModules.Modules) != 0 {
		t.Errorf("stored modules %v with %d modules, want %v and none", v.StoredModules.Known, len(v.StoredModules.Modules), BeyondLookBack)
	}
	if v.Counts.FilesWalked != 2 || src.olderCalls != 2 {
		t.Errorf("%d files walked after %d Older calls, want 2 and 2: the file past the cap is not used", v.Counts.FilesWalked, src.olderCalls)
	}
	// The walk goes to the cap once.
	storedModulesFrom(t, tr)
	if src.olderCalls != 2 {
		t.Errorf("Older called again after the walk ended at the cap: %d calls", src.olderCalls)
	}
	// With no older file at all, the list is in no journal file.
	src = source(file(0, session(0, pilot, pilotFID, "Sol", 1000)...))
	if v := storedModulesFrom(t, track(src)); v.StoredModules.Known != NotInJournals {
		t.Errorf("stored modules %v, want %v", v.StoredModules.Known, NotInJournals)
	}
	// A login still arriving is no reason: the game never writes the list
	// at a login.
	src = source(file(0, login(0, pilot, pilotFID), loadedShip(0, pilot, pilotFID, 1000)))
	if v := storedModulesFrom(t, track(src)); v.StoredModules.Known != NotInJournals || !v.LoginArriving {
		t.Errorf("stored modules %v during a login, want %v", v.StoredModules.Known, NotInJournals)
	}
}
