package commander

import (
	"reflect"
	"slices"
	"testing"
	"time"
)

// The made-up ships of the stored-ship tests. Ship types are the game's own;
// names, ids and figures are made up. Ship 1, the Sidewinder named "Made Up"
// with the ident "TP-01", is the ship flown at the login of aboard.

// shipList returns a list of stored ships written at Abraham Lincoln.
func shipList(minutes int, here []ListedShip, remote ...ListedShip) StoredShipsListed {
	return StoredShipsListed{Stamp: st(minutes), StationName: Some(lincoln), System: Some("Sol"), MarketID: Some(lincolnMarket),
		Here: here, Remote: remote}
}

// aspHere is ship 3, an Asp Explorer named "Made Up Two", as a list gives it
// among the ships here.
func aspHere() ListedShip {
	return ListedShip{ShipID: 3, TypeCode: "asp", TypeName: Some("Asp Explorer"), Name: Some("Made Up Two"),
		Value: Some(int64(6000000)), Hot: Some(false)}
}

// type6At is ship 4, a Type-6 Transporter with no name, as a list gives it
// among the remote ships: at a market, with a transfer quote.
func type6At(system string, market MarketID) ListedShip {
	return ListedShip{ShipID: 4, TypeCode: "type6", TypeName: Some("Type-6 Transporter"), Value: Some(int64(1000000)), Hot: Some(true),
		System: Some(system), MarketID: Some(market), TransferPrice: Some(int64(12345)), TransferTime: Some(int64(600))}
}

// type6InTransit is ship 4 as a list gives it in transit.
func type6InTransit() ListedShip {
	return ListedShip{ShipID: 4, TypeCode: "type6", TypeName: Some("Type-6 Transporter"), Value: Some(int64(1000000)),
		Hot: Some(false), InTransit: Some(true)}
}

// swapTo returns the ShipyardSwap line of a swap at Abraham Lincoln into a
// stored ship, which stores ship 1, the Sidewinder flown before.
func swapTo(minutes int, code string, id ShipID) ShipSwitched {
	return ShipSwitched{Stamp: st(minutes), TypeCode: code, ShipID: id,
		StoreShipID: Some(ShipID(1)), StoreOldShip: Some("SideWinder"), MarketID: Some(lincolnMarket)}
}

// shipsAt returns the stored ships of a State with events applied, at now,
// and fails the test when they are not known.
func shipsAt(t *testing.T, now time.Time, events ...Event) StoredShips {
	t.Helper()
	s := applied(events...).StoredShips(now)
	if s.Known != KnownYes {
		t.Fatalf("stored ships %v, want known", s.Known)
	}
	return s
}

// ships is shipsAt a day after the made-up journals start.
func ships(t *testing.T, events ...Event) StoredShips {
	t.Helper()
	return shipsAt(t, t0.Add(24*time.Hour), events...)
}

// shipIDsOf returns the ids of stored ships, in order.
func shipIDsOf(ss []StoredShip) []ShipID {
	out := make([]ShipID, len(ss))
	for i, s := range ss {
		out[i] = s.ID
	}
	return out
}

// shipOf returns the stored ship of an id, and fails the test when none is
// shown.
func shipOf(t *testing.T, s StoredShips, id ShipID) StoredShip {
	t.Helper()
	for _, sh := range s.Ships {
		if sh.ID == id {
			return sh
		}
	}
	t.Fatalf("no stored ship %d among %v", id, shipIDsOf(s.Ships))
	return StoredShip{}
}

func TestStoredShipList(t *testing.T) {
	t.Run("replaces_everything", func(t *testing.T) {
		s := ships(t, dockedAboard(
			shipList(3, []ListedShip{aspHere()}, type6At("Alpha Centauri", huttonMarket)),
			ShipRedeemed{Stamp: st(4), TypeCode: "eagle", ShipID: 6},
			StoredShipsListed{Stamp: st(5), StationName: Some(hutton), System: Some("Alpha Centauri"), MarketID: Some(huttonMarket),
				Remote: []ListedShip{type6At("Barnard's Star", unnamedMarket)}},
		)...)
		if got := shipIDsOf(s.Ships); !slices.Equal(got, []ShipID{4}) {
			t.Errorf("stored %v, want the second list's alone", got)
		}
		if !s.ListedAt.Equal(at(5)) || s.ChangesSinceList != 0 {
			t.Errorf("listed at %v with %d changes since, want %v and 0", s.ListedAt, s.ChangesSinceList, at(5))
		}
		want := Station{System: Some("Alpha Centauri"), Name: Some(hutton), MarketID: Some(huttonMarket)}
		if s.QuotedTo != want {
			t.Errorf("quoted to %+v, want %+v", s.QuotedTo, want)
		}
		if got := shipOf(t, s, 4); got.Place != atStation("Barnard's Star", Opt[string]{}, unnamedMarket) {
			t.Errorf("place %+v, want Barnard's Star", got.Place)
		}
	})
	t.Run("here_and_remote", func(t *testing.T) {
		s := ships(t, dockedAboard(shipList(3, []ListedShip{aspHere()}, type6At("Alpha Centauri", huttonMarket)))...)
		want := []StoredShip{
			{TypeCode: "type6", TypeName: "Type-6 Transporter", ID: 4,
				Place:        atStation("Alpha Centauri", Opt[string]{}, huttonMarket),
				TransferCost: Some(int64(12345)), TransferTime: Some(int64(600)), Value: Some(int64(1000000)), Hot: Some(true)},
			{TypeCode: "asp", TypeName: "Asp Explorer", ID: 3, Name: Some("Made Up Two"),
				Place: atStation("Sol", Some(lincoln), lincolnMarket), Value: Some(int64(6000000)), Hot: Some(false)},
		}
		if !reflect.DeepEqual(s.Ships, want) {
			t.Errorf("stored ships\n%+v\nwant\n%+v", s.Ships, want)
		}
		// A ship here has no transfer quote of its own: it is at the list's
		// station.
		if got := shipOf(t, s, 3); got.TransferCost.Given || got.TransferTime.Given {
			t.Errorf("transfer %v %v of a ship here, want none", got.TransferCost, got.TransferTime)
		}
	})
	t.Run("in_transit_keeps_its_arrival", func(t *testing.T) {
		events := dockedAboard(
			shipList(3, nil, type6At("Alpha Centauri", huttonMarket)),
			ShipTransferStarted{Stamp: st(10), ShipID: 4, TypeCode: Some("type6"), TransferTime: Some(int64(3600)), MarketID: Some(lincolnMarket)},
			shipList(20, nil, type6InTransit()),
		)
		arrival := at(10).Add(time.Hour)
		got := shipOf(t, shipsAt(t, at(30), events...), 4)
		if !got.Place.InTransit || got.Place.ArrivesAt != Some(arrival) {
			t.Errorf("place %+v, want in transit, arriving at %v", got.Place, arrival)
		}
		if got.TransferCost.Given || got.TransferTime.Given {
			t.Errorf("transfer %v %v, want none for a ship in transit", got.TransferCost, got.TransferTime)
		}
		got = shipOf(t, shipsAt(t, arrival.Add(time.Second), events...), 4)
		if got.Place != atStation("Sol", Some(lincoln), lincolnMarket) {
			t.Errorf("place after the arrival %+v, want Abraham Lincoln, where it was sent", got.Place)
		}
		// Matched on the ship's id: another ship in transit does not take the
		// arrival.
		other := type6InTransit()
		other.ShipID = 8
		events[len(events)-1] = shipList(20, nil, other)
		if got := shipOf(t, shipsAt(t, at(30), events...), 8); !got.Place.InTransit || got.Place.ArrivesAt.Given || got.Place.Station != (Station{}) {
			t.Errorf("place %+v, want in transit, with no arrival and no place", got.Place)
		}
		// A ship sent for before any list is held keeps its arrival too.
		events = dockedAboard(
			ShipTransferStarted{Stamp: st(10), ShipID: 4, TypeCode: Some("type6"), TransferTime: Some(int64(3600)), MarketID: Some(lincolnMarket)},
			shipList(20, nil, type6InTransit()),
		)
		if got := shipOf(t, shipsAt(t, at(30), events...), 4); got.Place.ArrivesAt != Some(arrival) {
			t.Errorf("place %+v, want the arrival of the transfer before the first list", got.Place)
		}
	})
	t.Run("in_transit_with_no_transfer_held", func(t *testing.T) {
		got := shipOf(t, shipsAt(t, at(60*24*1000), dockedAboard(shipList(3, nil, type6InTransit()))...), 4)
		if !got.Place.InTransit || got.Place.ArrivesAt.Given || got.Place.Station != (Station{}) {
			t.Errorf("place %+v, want in transit, with no arrival and no place, however late", got.Place)
		}
	})
}

func TestStoredShipLines(t *testing.T) {
	list := shipList(3, []ListedShip{aspHere()}, type6At("Alpha Centauri", huttonMarket))
	// changed returns the stored ships after events, which follow a login
	// aboard ship 1 docked at Abraham Lincoln and the list, and the State.
	changed := func(t *testing.T, events ...Event) (StoredShips, *State) {
		t.Helper()
		s := applied(dockedAboard(append([]Event{list}, events...)...)...)
		got := s.StoredShips(at(60))
		if got.Known != KnownYes {
			t.Fatalf("stored ships %v, want known", got.Known)
		}
		return got, s
	}
	here := atStation("Sol", Some(lincoln), lincolnMarket)
	// sidewinderStored is ship 1 as stored since the list, at Abraham
	// Lincoln: with the names the login gave it, and no value, heat or
	// transfer quote.
	sidewinderStored := StoredShip{TypeCode: "sidewinder", TypeName: "Sidewinder", ID: 1,
		Name: Some("Made Up"), Ident: Some("TP-01"), Place: here}

	t.Run("swap_stores_the_old_ship", func(t *testing.T) {
		got, s := changed(t, swapTo(5, "asp", 3))
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4, 1}) || got.ChangesSinceList != 1 {
			t.Fatalf("stored %v after %d changes, want 4 and 1 after 1: the Asp Explorer is flown", ids, got.ChangesSinceList)
		}
		if sh := shipOf(t, got, 1); !reflect.DeepEqual(sh, sidewinderStored) {
			t.Errorf("ship stored\n%+v\nwant\n%+v", sh, sidewinderStored)
		}
		if f := s.Ship(); f.ID != Some(ShipID(3)) {
			t.Errorf("ship flown %v, want 3", f.ID)
		}
	})
	t.Run("swap_sells_the_old_ship", func(t *testing.T) {
		got, _ := changed(t, ShipSwitched{Stamp: st(5), TypeCode: "asp", ShipID: 3, SellShipID: Some(ShipID(1)), MarketID: Some(lincolnMarket)})
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4}) || got.ChangesSinceList != 1 {
			t.Errorf("stored %v after %d changes, want 4 alone after 1", ids, got.ChangesSinceList)
		}
		// A swap that sells the ship flown before removes it, stored or not:
		// back into the Sidewinder, selling the Asp Explorer.
		got, _ = changed(t, swapTo(5, "asp", 3),
			ShipSwitched{Stamp: st(6), TypeCode: "sidewinder", ShipID: 1, SellShipID: Some(ShipID(3)), MarketID: Some(lincolnMarket)})
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4}) {
			t.Errorf("stored %v, want 4 alone", ids)
		}
	})
	t.Run("purchase_stores_the_old_ship", func(t *testing.T) {
		got, s := changed(t,
			ShipBought{Stamp: st(5), TypeCode: "eagle", StoreShipID: Some(ShipID(1)), StoreOldShip: Some("SideWinder"), MarketID: Some(lincolnMarket)},
			ShipSwitched{Stamp: st(5), TypeCode: "eagle", TypeName: Some("Eagle"), ShipID: 5},
		)
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4, 3, 1}) || got.ChangesSinceList != 1 {
			t.Fatalf("stored %v after %d changes, want 4, 3 and 1 after 1", ids, got.ChangesSinceList)
		}
		if sh := shipOf(t, got, 1); !reflect.DeepEqual(sh, sidewinderStored) {
			t.Errorf("ship stored\n%+v\nwant\n%+v", sh, sidewinderStored)
		}
		if f := s.Ship(); f.ID != Some(ShipID(5)) {
			t.Errorf("ship flown %v, want the new ship 5", f.ID)
		}
	})
	t.Run("purchase_sells_the_old_ship", func(t *testing.T) {
		got, _ := changed(t,
			ShipBought{Stamp: st(5), TypeCode: "eagle", SellShipID: Some(ShipID(1)), MarketID: Some(lincolnMarket)},
			ShipSwitched{Stamp: st(5), TypeCode: "eagle", ShipID: 5},
		)
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4, 3}) || got.ChangesSinceList != 1 {
			t.Errorf("stored %v after %d changes, want 4 and 3 after 1", ids, got.ChangesSinceList)
		}
	})
	t.Run("sale", func(t *testing.T) {
		got, _ := changed(t, ShipSold{Stamp: st(5), ShipID: 4, MarketID: Some(lincolnMarket)})
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{3}) || got.ChangesSinceList != 1 {
			t.Errorf("stored %v after %d changes, want 3 alone after 1", ids, got.ChangesSinceList)
		}
	})
	t.Run("sale_on_rebuy", func(t *testing.T) {
		got, _ := changed(t, ShipSold{Stamp: st(5), ShipID: 3})
		if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4}) || got.ChangesSinceList != 1 {
			t.Errorf("stored %v after %d changes, want 4 alone after 1", ids, got.ChangesSinceList)
		}
	})
	t.Run("transfer", func(t *testing.T) {
		_, s := changed(t, ShipTransferStarted{Stamp: st(5), ShipID: 4, TypeCode: Some("type6"), TransferTime: Some(int64(600)), MarketID: Some(lincolnMarket)})
		got := s.StoredShips(at(6))
		sh := shipOf(t, got, 4)
		want := StoredPlace{InTransit: true, ArrivesAt: Some(at(15)), Station: Station{System: Some("Sol"), Name: Some(lincoln), MarketID: Some(lincolnMarket)}}
		if sh.Place != want || sh.TransferCost.Given || sh.TransferTime.Given || got.ChangesSinceList != 1 {
			t.Errorf("ship %+v after %d changes, want in transit to Abraham Lincoln, with no transfer quote, after 1", sh, got.ChangesSinceList)
		}
		if sh.Value != Some(int64(1000000)) || sh.TypeName != "Type-6 Transporter" {
			t.Errorf("ship %+v, want the list's value and type kept", sh)
		}
	})
	t.Run("redeemed_ship_is_stored_not_flown", func(t *testing.T) {
		got, s := changed(t, ShipRedeemed{Stamp: st(5), TypeCode: "eagle", TypeName: Some("Eagle"), ShipID: 6})
		want := StoredShip{TypeCode: "eagle", TypeName: "Eagle", ID: 6, Place: here}
		if sh := shipOf(t, got, 6); !reflect.DeepEqual(sh, want) || got.ChangesSinceList != 1 {
			t.Errorf("ship redeemed %+v after %d changes\nwant %+v after 1", sh, got.ChangesSinceList, want)
		}
		if f := s.Ship(); f.ID != Some(ShipID(1)) || f.TypeCode != "sidewinder" {
			t.Errorf("ship flown %+v, want the Sidewinder still", f)
		}
	})
	t.Run("module_lines_change_nothing", func(t *testing.T) {
		before, _ := changed(t)
		got, _ := changed(t,
			ModuleBought{Stamp: st(5), MarketID: Some(lincolnMarket), Slot: "Slot01_Size4", BuyItem: shieldCode, StoredItem: Some(shieldCode)},
			ModuleStored{Stamp: st(6), MarketID: Some(lincolnMarket), Slot: "MediumHardpoint1", StoredItem: weaponCode},
			StoredModuleFetched{Stamp: st(7), StorageSlot: 1, StoredItem: fsdCode, TransferTime: Some(int64(60))},
		)
		if !reflect.DeepEqual(got, before) {
			t.Errorf("stored ships %+v, want %+v", got, before)
		}
	})
}

func TestShipFlownIsNeverStored(t *testing.T) {
	// A list that names the ship flown: it is not shown.
	s := ships(t, dockedAboard(shipList(3, []ListedShip{aspHere(), {ShipID: 1, TypeCode: "sidewinder"}}))...)
	if got := shipIDsOf(s.Ships); !slices.Equal(got, []ShipID{3}) {
		t.Errorf("stored %v, want 3 alone: ship 1 is flown", got)
	}
	// A swap into a stored ship takes it out, and a swap back stores it again,
	// at the swap's market.
	events := dockedAboard(
		shipList(3, nil, type6At("Alpha Centauri", huttonMarket)),
		swapTo(5, "type6", 4),
	)
	if got := shipIDsOf(ships(t, events...).Ships); !slices.Equal(got, []ShipID{1}) {
		t.Errorf("stored %v after the swap into 4, want 1 alone", got)
	}
	events = append(events, ShipSwitched{Stamp: st(6), TypeCode: "sidewinder", ShipID: 1,
		StoreShipID: Some(ShipID(4)), StoreOldShip: Some("Type6"), MarketID: Some(lincolnMarket)})
	got := ships(t, events...)
	if ids := shipIDsOf(got.Ships); !slices.Equal(ids, []ShipID{4}) {
		t.Fatalf("stored %v after the swap back, want 4 alone", ids)
	}
	if sh := shipOf(t, got, 4); sh.Place != atStation("Sol", Some(lincoln), lincolnMarket) || sh.TransferCost.Given {
		t.Errorf("ship %+v, want at Abraham Lincoln, with no transfer quote", sh)
	}
	// A login aboard a stored ship: it is not shown while flown.
	events = append(dockedAboard(shipList(3, []ListedShip{aspHere()})),
		login(10, pilot, pilotFID), GameLoaded{Stamp: st(10), AccountID: Some(pilotFID), Name: pilot, Vessel: Some("Asp"), ShipID: Some(ShipID(3))})
	if got := shipIDsOf(ships(t, events...).Ships); len(got) != 0 {
		t.Errorf("stored %v during a login aboard ship 3, want none", got)
	}
}

func TestTransferredShipArrival(t *testing.T) {
	events := dockedAboard(
		shipList(3, nil, type6At("Alpha Centauri", huttonMarket)),
		ShipTransferStarted{Stamp: st(10), ShipID: 4, TypeCode: Some("type6"), TransferTime: Some(int64(600)), MarketID: Some(lincolnMarket)},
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
			if got := shipOf(t, shipsAt(t, c.now, events...), 4); got.Place != c.want {
				t.Errorf("place %+v, want %+v", got.Place, c.want)
			}
		})
	}
	// The destination is where the player was when the line was written, not
	// where they are now.
	later := append(slices.Clone(events), Undocked{Stamp: st(11)}, jumped(12, "Achenar"))
	if got := shipOf(t, shipsAt(t, arrival.Add(time.Second), later...), 4); got.Place != atStation("Sol", Some(lincoln), lincolnMarket) {
		t.Errorf("place %+v after the player left, want Abraham Lincoln", got.Place)
	}
}

func TestStoredShipNames(t *testing.T) {
	t.Run("from_the_list", func(t *testing.T) {
		got := shipOf(t, ships(t, dockedAboard(shipList(3, []ListedShip{aspHere()}))...), 3)
		if got.Name != Some("Made Up Two") || got.Ident.Given {
			t.Errorf("name %v, ident %v; want the list's name and no ident", got.Name, got.Ident)
		}
	})
	t.Run("from_a_loadout", func(t *testing.T) {
		// The Asp Explorer, flown once, whose loadout line named it, then
		// stored again; the list names it with no name.
		unnamed := aspHere()
		unnamed.Name = Opt[string]{}
		events := dockedAboard(
			swapTo(3, "asp", 3),
			ShipSeen{Stamp: st(4), TypeCode: "asp", ShipID: 3, ShipName: Some("Made Up Three"), ShipIdent: Some("TP-03")},
			ShipSwitched{Stamp: st(5), TypeCode: "sidewinder", ShipID: 1, StoreShipID: Some(ShipID(3)), StoreOldShip: Some("Asp"), MarketID: Some(lincolnMarket)},
			shipList(6, []ListedShip{unnamed}),
		)
		got := shipOf(t, ships(t, events...), 3)
		if got.Name != Some("Made Up Three") || got.Ident != Some("TP-03") {
			t.Errorf("name %v, ident %v; want the loadout's", got.Name, got.Ident)
		}
		// A rename of the stored ship is its name from then on.
		events = append(events, ShipRenamed{Stamp: st(7), ShipID: 3, ShipName: Some("Made Up Four")})
		if got := shipOf(t, ships(t, events...), 3); got.Name != Some("Made Up Four") || got.Ident != Some("TP-03") {
			t.Errorf("name %v, ident %v; want the rename's name and the loadout's ident", got.Name, got.Ident)
		}
	})
	t.Run("no_name", func(t *testing.T) {
		got := shipOf(t, ships(t, dockedAboard(shipList(3, nil, type6At("Alpha Centauri", huttonMarket)))...), 4)
		if got.Name.Given || got.Ident.Given {
			t.Errorf("name %v, ident %v; want neither", got.Name, got.Ident)
		}
		// The type is shown by its code, as the journal wrote it, when no line
		// gave a display name.
		ship := type6At("Alpha Centauri", huttonMarket)
		ship.TypeName = Opt[string]{}
		ship.TypeCode = "Type6"
		if got := shipOf(t, ships(t, dockedAboard(shipList(3, nil, ship))...), 4); got.TypeName != "Type6" || got.TypeCode != "type6" {
			t.Errorf("type %q (%q), want the code as written", got.TypeName, got.TypeCode)
		}
	})
}

func TestStoredShipsOrder(t *testing.T) {
	cobra := ListedShip{ShipID: 7, TypeCode: "cobramkiii", TypeName: Some("Cobra Mk III")}
	s := shipsAt(t, at(6), dockedAboard(
		shipList(3, []ListedShip{aspHere(), cobra}, type6InTransit(), func() ListedShip {
			l := type6At("Alpha Centauri", huttonMarket)
			l.ShipID = 9
			return l
		}()),
	)...)
	if got, want := shipIDsOf(s.Ships), []ShipID{9, 3, 7, 4}; !slices.Equal(got, want) {
		t.Errorf("order %v, want %v: by system, station and type, in transit last", got, want)
	}
}

func TestStoredShipWarnings(t *testing.T) {
	s := ships(t, dockedAboard(shipList(3, []ListedShip{aspHere()}, type6At("Barnard's Star", unnamedMarket)))...)
	if w := StoredShipWarnings(s.Ships); !reflect.DeepEqual(w, []Warning{{Kind: WarnStationNotNamed, Count: 1}}) {
		t.Errorf("warnings %v, want one ship at a station not named", w)
	}
	if w := StoredShipWarnings(nil); w != nil {
		t.Errorf("warnings of nothing shown %v, want none", w)
	}
}

func needStoredShipListTest(t *testing.T) {
	for name, h := range map[string][]Batch{
		"a list":                  held(file(0, login(0, pilot, pilotFID), shipList(1, nil))),
		"a list in an older file": held(file(0, login(0, pilot, pilotFID), shipList(1, nil)), file(1, login(1440, pilot, pilotFID))),
		"a list, then another commander's session": held(file(0, login(0, pilot, pilotFID), shipList(1, nil),
			login(2, other, otherFID), login(3, pilot, pilotFID))),
	} {
		if !found(needStoredShipList, h) {
			t.Errorf("%s did not meet the need", name)
		}
	}
	for name, h := range map[string][]Batch{
		"no list": held(file(0, login(0, pilot, pilotFID),
			ShipRedeemed{Stamp: st(1), TypeCode: "eagle", ShipID: 6})),
		"a list before any login":  held(file(0, shipList(0, nil), login(1, pilot, pilotFID))),
		"another commander's list": held(file(0, login(0, other, otherFID), shipList(1, nil), login(2, pilot, pilotFID))),
		"a list in a Legacy file": held(legacyFile(0, login(0, pilot, pilotFID), shipList(1, nil)),
			file(1, login(1440, pilot, pilotFID))),
		"a list of stored modules": held(file(0, login(0, pilot, pilotFID), moduleList(1))),
	} {
		if found(needStoredShipList, h) {
			t.Errorf("%s met the need", name)
		}
	}
}

// storedShipsFrom asks a Tracker for StoredShips and fails the test on an
// error.
func storedShipsFrom(t *testing.T, tr *Tracker) StoredShipsView {
	t.Helper()
	v, err := tr.StoredShips(t.Context())
	if err != nil {
		t.Fatalf("StoredShips: %v", err)
	}
	return v
}

func walkStoredShipsInAnOlderFile(t *testing.T) {
	// The list in the oldest file; a swap since, in the newest.
	src := source(
		file(-30, dockedAboard(shipList(3, []ListedShip{aspHere()}, type6At("Alpha Centauri", huttonMarket)))...),
		file(-1, session(-1440, pilot, pilotFID, "Sol", 1000)...),
		file(0, append(session(0, pilot, pilotFID, "Sol", 1000), dockedAtLincoln(5), swapTo(6, "asp", 3))...),
	)
	v := storedShipsFrom(t, track(src))
	s := v.StoredShips
	if s.Known != KnownYes || !s.ListedAt.Equal(at(3)) {
		t.Fatalf("stored ships %v listed at %v, want the older file's list", s.Known, s.ListedAt)
	}
	if got := shipIDsOf(s.Ships); !slices.Equal(got, []ShipID{4, 1}) || s.ChangesSinceList != 1 {
		t.Errorf("stored %v with %d changes, want 4 and 1 after 1", got, s.ChangesSinceList)
	}
	if v.Flying.Known != KnownYes || v.Flying.ID != Some(ShipID(3)) {
		t.Errorf("flying %+v, want ship 3", v.Flying)
	}
	// The walk reads every file inside the look-back, so it asks for one more
	// after the oldest and is told there is none.
	if v.Counts.FilesWalked != 3 || src.olderCalls != 3 {
		t.Errorf("%d files walked after %d Older calls, want 3 and 3", v.Counts.FilesWalked, src.olderCalls)
	}

	// The list in the newest file, after a login on foot: the ship flown is
	// in an older file.
	src = source(
		file(-1, session(-1440, pilot, pilotFID, "Sol", 1000)...),
		file(0, login(0, pilot, pilotFID), loadedIn(0, pilot, pilotFID, "FlightSuit", 1000), shipList(1, []ListedShip{aspHere()})),
	)
	v = storedShipsFrom(t, track(src))
	if v.StoredShips.Known != KnownYes || v.Flying.Known != KnownYes || v.Flying.ID != Some(ShipID(1)) {
		t.Errorf("stored ships %v, flying %+v; want both known, flying ship 1", v.StoredShips.Known, v.Flying)
	}
	if v.Counts.FilesWalked != 2 || src.olderCalls != 2 {
		t.Errorf("%d files walked after %d Older calls, want 2 and 2", v.Counts.FilesWalked, src.olderCalls)
	}

	// No list inside the look-back: not found in it, with the ship flown
	// still shown.
	src = source(
		file(-181, dockedAboard(shipList(3, []ListedShip{aspHere()}))...),
		file(0, session(0, pilot, pilotFID, "Sol", 1000)...),
	)
	v = storedShipsFrom(t, track(src))
	if v.StoredShips.Known != BeyondLookBack || len(v.StoredShips.Ships) != 0 || v.Flying.Known != KnownYes {
		t.Errorf("stored ships %v with %d ships, flying %v; want %v, none, and the ship flown known",
			v.StoredShips.Known, len(v.StoredShips.Ships), v.Flying.Known, BeyondLookBack)
	}
}
