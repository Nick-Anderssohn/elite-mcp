package commander

import "testing"

// TestShipNameRule checks the one rule for what a line's ship name and ident
// mean, on every path that takes them from a line: a login, a loadout line, a
// rename and an entry of a list of stored ships. The game writes a ship with
// no name as an empty name or a name of one space, and a login with no ident
// of the player's own as an empty ident. Names and idents are made up.
func TestShipNameRule(t *testing.T) {
	// named is a loadout line of ship 1, the Sidewinder, that names it.
	named := func(minutes int) ShipSeen {
		return ShipSeen{Stamp: st(minutes), TypeCode: "sidewinder", ShipID: 1, ShipName: Some("Made Up"), ShipIdent: Some("TP-01")}
	}
	// loadout is a loadout line of ship 1 with a name and an ident as given.
	loadout := func(minutes int, name, ident Opt[string]) ShipSeen {
		return ShipSeen{Stamp: st(minutes), TypeCode: "sidewinder", ShipID: 1, ShipName: name, ShipIdent: ident}
	}
	// loginAs is a login aboard ship 1 with a name and an ident as given.
	loginAs := func(minutes int, name, ident Opt[string]) []Event {
		l := loadedShip(minutes, pilot, pilotFID, 1000)
		l.ShipName, l.ShipIdent = name, ident
		return []Event{login(minutes, pilot, pilotFID), l}
	}
	// flown returns the ship flown once events are applied.
	flown := func(events ...Event) ShipIdentity { return applied(events...).Ship() }
	// check fails the test unless the ship's name and ident are as wanted.
	check := func(t *testing.T, what string, name, ident, wantName, wantIdent Opt[string]) {
		t.Helper()
		if name != wantName || ident != wantIdent {
			t.Errorf("%s: name %+v, ident %+v; want %+v, %+v", what, name, ident, wantName, wantIdent)
		}
	}
	none := Opt[string]{}
	noName := Some("")

	t.Run("login_empty_name", func(t *testing.T) {
		sh := flown(loginAs(0, Some(""), Some(""))...)
		check(t, "a first login", sh.Name, sh.Ident, noName, none)
		// A login that gives an empty name says the ship has none, after a
		// line that named it.
		events := append(loginAs(0, Some("Made Up"), Some("TP-01")), loginAs(10, Some(""), Some(""))...)
		sh = flown(events...)
		check(t, "a later login", sh.Name, sh.Ident, noName, Some("TP-01"))
	})
	t.Run("loadout_empty_name", func(t *testing.T) {
		sh := flown(login(0, pilot, pilotFID), loadout(1, Some(""), Some("TP-01")))
		check(t, "the first loadout", sh.Name, sh.Ident, noName, Some("TP-01"))
		sh = flown(login(0, pilot, pilotFID), named(1), loadout(2, Some(""), Some("TP-01")))
		check(t, "after a named loadout", sh.Name, sh.Ident, noName, Some("TP-01"))
	})
	t.Run("loadout_name_of_one_space", func(t *testing.T) {
		sh := flown(login(0, pilot, pilotFID), loadout(1, Some(" "), Some("TP-01")))
		check(t, "the first loadout", sh.Name, sh.Ident, noName, Some("TP-01"))
		sh = flown(login(0, pilot, pilotFID), named(1), loadout(2, Some(" "), Some("TP-01")))
		check(t, "after a named loadout", sh.Name, sh.Ident, noName, Some("TP-01"))
		sh = flown(login(0, pilot, pilotFID), loadout(1, Some("   "), Some("TP-01")))
		check(t, "a name of several spaces", sh.Name, sh.Ident, noName, Some("TP-01"))
	})
	t.Run("rename_to_an_empty_name", func(t *testing.T) {
		for _, empty := range []string{"", " "} {
			sh := flown(login(0, pilot, pilotFID), named(1), ShipRenamed{Stamp: st(2), ShipID: 1, ShipName: Some(empty)})
			check(t, "renamed to "+quoted(empty), sh.Name, sh.Ident, noName, Some("TP-01"))
		}
	})
	t.Run("listed_with_an_empty_name", func(t *testing.T) {
		listed := aspHere()
		listed.Name = Some("")
		got := shipOf(t, ships(t, dockedAboard(shipList(3, []ListedShip{listed}))...), 3)
		check(t, "a ship only the list names", got.Name, got.Ident, noName, none)
		// After a loadout line that named it, the list's empty name says the
		// ship has none now; the ident stays.
		events := dockedAboard(
			swapTo(3, "asp", 3),
			ShipSeen{Stamp: st(4), TypeCode: "asp", ShipID: 3, ShipName: Some("Made Up Three"), ShipIdent: Some("TP-03")},
			ShipSwitched{Stamp: st(5), TypeCode: "sidewinder", ShipID: 1, StoreShipID: Some(ShipID(3)), StoreOldShip: Some("Asp"), MarketID: Some(lincolnMarket)},
			shipList(6, []ListedShip{listed}),
		)
		got = shipOf(t, ships(t, events...), 3)
		check(t, "a ship a loadout named", got.Name, got.Ident, noName, Some("TP-03"))
	})
	t.Run("listed_with_no_name_key", func(t *testing.T) {
		listed := aspHere()
		listed.Name = none
		got := shipOf(t, ships(t, dockedAboard(shipList(3, []ListedShip{listed}))...), 3)
		check(t, "a ship only the list names", got.Name, got.Ident, none, none)
		events := dockedAboard(
			swapTo(3, "asp", 3),
			ShipSeen{Stamp: st(4), TypeCode: "asp", ShipID: 3, ShipName: Some("Made Up Three"), ShipIdent: Some("TP-03")},
			ShipSwitched{Stamp: st(5), TypeCode: "sidewinder", ShipID: 1, StoreShipID: Some(ShipID(3)), StoreOldShip: Some("Asp"), MarketID: Some(lincolnMarket)},
			shipList(6, []ListedShip{listed}),
		)
		got = shipOf(t, ships(t, events...), 3)
		check(t, "a ship a loadout named", got.Name, got.Ident, Some("Made Up Three"), Some("TP-03"))
	})
	t.Run("login_empty_ident_keeps_the_loadouts", func(t *testing.T) {
		// The game's ident comes with the loadout line; a later login writes
		// the player's own ident, empty when they set none.
		events := append(loginAs(0, Some(""), Some("")), loadout(1, Some(" "), Some("TP-01")))
		events = append(events, loginAs(10, Some(""), Some(""))...)
		sh := flown(events...)
		check(t, "a later login", sh.Name, sh.Ident, noName, Some("TP-01"))
		events = append(events, loginAs(20, Some(""), Some("  "))...)
		sh = flown(events...)
		check(t, "a login with an ident of spaces", sh.Name, sh.Ident, noName, Some("TP-01"))
	})
	t.Run("loadout_empty_ident_keeps_the_one_held", func(t *testing.T) {
		for _, empty := range []string{"", " "} {
			sh := flown(login(0, pilot, pilotFID), named(1), loadout(2, Some("Made Up"), Some(empty)))
			check(t, "an ident of "+quoted(empty), sh.Name, sh.Ident, Some("Made Up"), Some("TP-01"))
		}
		sh := flown(login(0, pilot, pilotFID), named(1), loadout(2, Some("Made Up"), none))
		check(t, "no ident key", sh.Name, sh.Ident, Some("Made Up"), Some("TP-01"))
		sh = flown(login(0, pilot, pilotFID), loadout(1, Some("Made Up"), Some("")))
		check(t, "no ident held", sh.Name, sh.Ident, Some("Made Up"), none)
	})
	t.Run("rename_with_an_empty_ident_keeps_the_one_held", func(t *testing.T) {
		for _, empty := range []string{"", " "} {
			sh := flown(login(0, pilot, pilotFID), named(1),
				ShipRenamed{Stamp: st(2), ShipID: 1, ShipName: Some("Renamed"), ShipIdent: Some(empty)})
			check(t, "an ident of "+quoted(empty), sh.Name, sh.Ident, Some("Renamed"), Some("TP-01"))
		}
		// A rename of a ship not flown keeps its ident for when it is.
		sh := flown(login(0, pilot, pilotFID), named(1),
			ShipRenamed{Stamp: st(2), ShipID: 4, ShipName: Some("Stored"), ShipIdent: Some("TP-04")},
			ShipRenamed{Stamp: st(3), ShipID: 4, ShipIdent: Some("")},
			ShipSwitched{Stamp: st(4), TypeCode: "Eagle", ShipID: 4})
		check(t, "a ship renamed while stored", sh.Name, sh.Ident, Some("Stored"), Some("TP-04"))
	})
	t.Run("a_name_is_kept_as_written", func(t *testing.T) {
		sh := flown(login(0, pilot, pilotFID), loadout(1, Some(" Made Up "), Some(" TP-01")))
		check(t, "spaces around", sh.Name, sh.Ident, Some(" Made Up "), Some(" TP-01"))
		sh = flown(loginAs(0, Some("made up"), Some("tp-01"))...)
		check(t, "a login", sh.Name, sh.Ident, Some("made up"), Some("tp-01"))
		sh = flown(login(0, pilot, pilotFID), named(1), ShipRenamed{Stamp: st(2), ShipID: 1, ShipName: Some("A"), ShipIdent: Some("B")})
		check(t, "a rename", sh.Name, sh.Ident, Some("A"), Some("B"))
		listed := aspHere()
		listed.Name = Some(" Made Up Two")
		got := shipOf(t, ships(t, dockedAboard(shipList(3, []ListedShip{listed}))...), 3)
		check(t, "a listed ship", got.Name, got.Ident, Some(" Made Up Two"), none)
	})
}

// quoted returns a text in double quotes, for a test's message.
func quoted(s string) string { return `"` + s + `"` }
