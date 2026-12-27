package commander

import "time"

// Whose ship an id is, and what a question that names a ship by its id
// gives. The rules:
//
//   - A ship is named by its id alone, never by its name, its ident or its
//     type: two ships can share a type or a name.
//   - An id is one of the player's ships when it is the id of the ship the
//     player flies or of a stored ship, as the stored ships question shows
//     them. No other id is, and a ship that was sold is not, whether or not
//     the state still holds a loadout under its id: a sale takes the ship
//     out of the stored ships, and nothing more is kept of it.
//   - An id of 0 is an id like any other.
//   - Only the current commander's ships are looked at.
//   - A ship in storage is shown as the stored ships question shows it; its
//     loadout is the one held under its id (State.LoadoutOf), or, with none
//     held, not known for the reason the walk ended, never "not written
//     yet"; its capacity is that of its loadout; and its draw is
//     NotTheShipFlown, because the game keeps one ModulesInfo.json, written
//     for the ship the player is aboard. Its hold is not known either
//     (JumpShipNotFlown).

// WhoseShip says whose ship a question that names a ship by its id is of. It
// is a closed set of four values; the zero value is none of them.
type WhoseShip int

// The four cases of an id.
const (
	// TheShipFlown is the ship the player flies: its id is known, and is the
	// id asked. A question that names no ship is of it too.
	TheShipFlown WhoseShip = iota + 1
	// ShipInStorage is a ship of the player's stored ships, at a station or
	// in transit, as the stored ships question gives them for the view's
	// clock.
	ShipInStorage
	// NotThePlayersShip is an id that is neither, while both a list of stored
	// ships and the ship flown, with its id, are held: a ship that was sold
	// among them.
	NotThePlayersShip
	// ShipCannotBeTold is an id that is neither, while no list of stored
	// ships is held, or the ship flown or its id is not known: the journal
	// files read cannot say whether it is the player's.
	ShipCannotBeTold
)

// String returns the case's name, for logs and test failures.
func (w WhoseShip) String() string {
	switch w {
	case TheShipFlown:
		return "the ship flown"
	case ShipInStorage:
		return "a ship in storage"
	case NotThePlayersShip:
		return "not one of the player's ships"
	case ShipCannotBeTold:
		return "cannot be told"
	}
	return "unknown whose ship"
}

// whoseShip decides whose ship an id is, for the current commander, with the
// stored ships as they stand at now: the one place of the rule. For a ship in
// storage it also returns the stored ship, as StoredShips gives it.
func (s *State) whoseShip(id ShipID, now time.Time) (WhoseShip, StoredShip) {
	c := s.current
	flown := c != nil && c.ship.known && c.ship.id.Given
	if flown && c.ship.id.Value == id {
		return TheShipFlown, StoredShip{}
	}
	stored := s.StoredShips(now)
	if stored.Known != KnownYes {
		return ShipCannotBeTold, StoredShip{}
	}
	for _, sh := range stored.Ships {
		if sh.ID == id {
			return ShipInStorage, sh
		}
	}
	if !flown {
		return ShipCannotBeTold, StoredShip{}
	}
	return NotThePlayersShip, StoredShip{}
}

// shipNamed returns whose ship an id is, by whoseShip, with the ship and its
// loadout: for the ship flown, the ship and the loadout Loadout gives; for a
// ship in storage, those of storedShipLoadout; and for an id that is not the
// player's or cannot be told, neither. It is the one place that picks the
// ship and the loadout of the four cases, for every question that names a
// ship by its id.
func (s *State) shipNamed(id ShipID, now time.Time) (WhoseShip, ShipIdentity, Loadout) {
	whose, stored := s.whoseShip(id, now)
	switch whose {
	case TheShipFlown:
		return whose, s.Ship(), s.CurrentLoadout()
	case ShipInStorage:
		ship, l := s.storedShipLoadout(stored)
		return whose, ship, l
	}
	return whose, ShipIdentity{}, Loadout{}
}

// storedShipLoadout returns the ship and the loadout of a ship in storage:
// the ship as the stored ships question shows it, and the loadout held under
// its id, or, with none held, not known for the reason the walk ended. A
// login still arriving writes no loadout of a stored ship, so it is never
// NotWrittenYet.
func (s *State) storedShipLoadout(sh StoredShip) (ShipIdentity, Loadout) {
	ship := ShipIdentity{
		Known:    KnownYes,
		TypeCode: sh.TypeCode,
		TypeName: sh.TypeName,
		ID:       Some(sh.ID),
		Name:     sh.Name,
		Ident:    sh.Ident,
	}
	l, ok := s.LoadoutOf(sh.ID)
	if !ok {
		l = Loadout{Known: s.missing}
	}
	return ship, l
}
