package statetools

import (
	"fmt"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds what ship_loadout and engineering_plan share about a ship
// named by its id, ship_id: the argument's limit, the two refusals, and the
// words of a ship in storage. Whose ship an id is, commander decides
// (commander.WhoseShip); this file only words each case.

// shipIDProp is the limit of ship_id: a whole number of 0 or more. Left out
// or null it is not given; 0 is a ship's id.
func shipIDProp() toolkit.Prop {
	least := 0.0
	return toolkit.Prop{Min: &least}
}

// notThePlayersShipText is the refusal of an id that is no ship of the
// player's, while the ship flown and the list of stored ships are known. %d
// is the id the caller gave.
const notThePlayersShipText = "No ship of the player has the id %d: it is not the ship the player flies, " +
	"and none of the stored ships the server holds has that id. " +
	"A ship that was sold is no longer the player's, and is not reported even where the journals still hold its loadout. " +
	"Call stored_ships for the ids: flying.id is the ship flown's, and each row of ships has its own. " +
	"Then call again with one of them in ship_id, or without ship_id for the ship the player flies."

// shipCannotBeToldText is the refusal of an id the server cannot place: the
// journal files read do not hold both the ship flown and the list of stored
// ships. The first %d is the id the caller gave, the second the look-back's
// days.
const shipCannotBeToldText = "The server cannot tell whether a ship of the id %d is the player's: " +
	"the journal files it reads, those of the last %d days, do not hold both the ship the player flies and the game's list of stored ships. " +
	"The game writes that list when the player opens the shipyard at any station, and the ship flown at each login aboard a ship. " +
	"Call again without ship_id for the ship the player flies."

// refuseShip returns the refusal the model reads for a view asked by the id
// id, when commander found it no ship of the player's or could not tell;
// nil when id is nil, or the view is of the ship flown or a ship in storage.
func refuseShip(id *uint64, whose commander.WhoseShip) error {
	if id == nil {
		return nil
	}
	switch whose {
	case commander.NotThePlayersShip:
		return toolkit.UserError(fmt.Sprintf(notThePlayersShipText, *id))
	case commander.ShipCannotBeTold:
		return toolkit.UserError(fmt.Sprintf(shipCannotBeToldText, *id, lookBackDays))
	}
	return nil
}

// inStorage is ship_in_storage: true for a view of a ship in storage, and
// otherwise absent.
func inStorage(whose commander.WhoseShip) *bool {
	if whose != commander.ShipInStorage {
		return nil
	}
	return ptr(true)
}

// storedShipNotGiven is why a ship's name or ident that no journal file read
// gives is not known, for a ship in storage: "The game has not written it
// yet." is true of the ship flown just after a swap, and not of a ship in
// storage.
const storedShipNotGiven = "No journal file the server read gives it for this ship, which is in storage."
