package commander

import (
	"cmp"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The ships the player has in storage, and the rules that keep them between
// the game's own lists. The game writes the list only when the player opens a
// shipyard, never at a login, so the walk back finds it in whichever file last
// held one. Each rule is a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4
// ("Stored ships and stored modules"), or of the fleet cycle's plan, written
// here in this project's own words:
//
//   - A list replaces everything held. A ship it lists as here is at the
//     list's own station. A ship it lists as remote has a system and a market,
//     or is in transit, and has the price and time of a transfer.
//   - A ship the list names as in transit keeps the arrival time and place the
//     server held for it, matched on ship id. The list itself gives neither.
//   - The ship being flown is never in the list: a view leaves it out,
//     whatever is held.
//   - A swap takes the ship it names out of storage. It stores the ship flown
//     before at the line's market, in the system the player is in, when the
//     line says that ship was stored; it removes that ship when the line says
//     it was sold. A purchase does the same with the ship flown before.
//   - A sale removes the ship, a sale on rebuy too.
//   - A transfer puts the ship in transit to the station the player is at,
//     where it arrives TransferTime seconds after the line: until the clock
//     has passed that time it is in transit, with its arrival time; at that
//     very second it is still in transit. A ship sent for that no list has
//     named yet is held all the same, so that a list naming it in transit
//     keeps its arrival.
//   - A redeemed ship goes into storage at the station the player is at. It
//     is not the ship flown.
//   - A ship's name and ident are those the journal has given for its id: on a
//     list, a loadout line or a rename, each meaning what shipNames.with says.
//     Its type is shown by the latest display
//     name the journal gave for its code, as the ship flown's is; a list and a
//     redemption give display names too.
//   - A transfer price and time are those of the last list, quoted to the
//     station where that list was written. A ship stored since then has
//     neither, and nor has one sent for since.
//   - A ship's rebuy cost is the one the game wrote with the last loadout
//     line held for its id, with that line's time: the loadout held keeps
//     it. A ship with no loadout held, or whose line gave none, has none.
//
// The lines are applied whether a list is held or not: a list replaces
// everything, but a transfer before it gives the arrival of a ship it names as
// in transit. The value is known only from a list. The stored ships are kept
// by commander, as every part of the state is.

// StoredShip is one stored ship, as a view shows it.
type StoredShip struct {
	// TypeCode is the game's code of the ship's type, in normal form; empty
	// when no line held named it.
	TypeCode string
	// TypeName is the latest display name the journal gave for TypeCode, or
	// the code as the journal wrote it when it gave none.
	TypeName string
	ID       ShipID
	// Name is the name the journal last gave this ship's id: given and empty
	// when the ship has none, not given when the journal has given none.
	Name Opt[string]
	// Ident is the ident the journal last gave this ship's id: the player's
	// own, or the one the game gave the ship. Never given and empty.
	Ident Opt[string]
	Place StoredPlace
	// TransferCost, in credits, and TransferTime, in seconds, are the last
	// list's figures for a transfer to the station where it was written. Not
	// given for a ship stored or sent for since, nor for one in transit, nor
	// for one the list named as here.
	TransferCost Opt[int64]
	TransferTime Opt[int64]
	// Value, in credits, is the last list's; not given for a ship stored
	// since.
	Value Opt[int64]
	// Rebuy is the ship's rebuy cost in credits, as the game wrote it with
	// the last loadout line held for the ship's id, 0 among them; RebuyAsOf
	// is that line's time. Neither is given when no loadout is held for the
	// id, or its line gave no rebuy cost. A module line since does not change
	// them: they are the line's own figure, never worked out.
	Rebuy     Opt[int64]
	RebuyAsOf Opt[time.Time]
}

// StoredShips is the ships the player has in storage: the game's last list,
// with every line since applied. Its values are set only when Known is
// KnownYes, which is once a list has been read.
type StoredShips struct {
	Known Known
	// ListedAt is the time of the game's last list.
	ListedAt time.Time
	// QuotedTo is the station where the last list was written: every transfer
	// price and time is for a transfer to it.
	QuotedTo Station
	// ChangesSinceList is how many lines since the last list changed what is
	// stored.
	ChangesSinceList int
	// Ships is every ship stored but the ship flown: those at a station
	// first, by system, station and market; then those in transit; each by
	// type and id.
	Ships []StoredShip
}

// StoredShipsView answers where the player's ships are stored, beside the
// ship the player flies, which is in no list. Its Meta carries no warning
// about a stored ship: an answer adds StoredShipWarnings of the ships it
// shows.
type StoredShipsView struct {
	Meta
	// Flying is the ship the player flies, as StatusView shows it.
	Flying      ShipIdentity
	StoredShips StoredShips
}

// heldStoredShips is one commander's stored ships: the last list, with every
// line since applied.
type heldStoredShips struct {
	listed   bool
	listAt   time.Time
	quotedTo listStation
	changes  int
	ships    []storedShip
}

// storedShip is what is held of one stored ship. Its name and ident are not
// held here: they are the commander's names for its id.
type storedShip struct {
	id      ShipID
	code    string // in normal form
	written string // as the journal wrote it
	place   heldPlace
	cost    Opt[int64]
	time    Opt[int64]
	value   Opt[int64]
}

// index returns the index of the ship of an id, or -1.
func (h *heldStoredShips) index(id ShipID) int {
	return slices.IndexFunc(h.ships, func(s storedShip) bool { return s.id == id })
}

// put stores a ship, in place of any held with its id.
func (h *heldStoredShips) put(s storedShip) {
	if i := h.index(s.id); i >= 0 {
		h.ships[i] = s
		return
	}
	h.ships = append(h.ships, s)
}

// remove takes the ship of an id out of storage, and says whether one was
// held.
func (h *heldStoredShips) remove(id ShipID) bool {
	i := h.index(id)
	if i < 0 {
		return false
	}
	h.ships = slices.Delete(h.ships, i, i+1)
	return true
}

// inTransitOf returns the place held for the ship of an id that a transfer
// sent on its way, with its arrival.
func (h *heldStoredShips) inTransitOf(id ShipID) (heldPlace, bool) {
	if i := h.index(id); i >= 0 && h.ships[i].place.moving && h.ships[i].place.arrives.Given {
		return h.ships[i].place, true
	}
	return heldPlace{}, false
}

// listShips applies a list of stored ships: it replaces everything held. A
// ship it names as in transit keeps the arrival and place held for its id.
// The names and display names it gives are kept.
func (c *commanderState) listShips(s *State, e StoredShipsListed) {
	h := &c.storedShips
	out := make([]storedShip, 0, len(e.Here)+len(e.Remote))
	for _, l := range e.Here {
		out = append(out, c.listedShip(s, l, heldPlace{system: e.System, market: e.MarketID}))
	}
	for _, l := range e.Remote {
		sh := c.listedShip(s, l, heldPlace{system: l.System, market: l.MarketID})
		if l.InTransit.Value {
			sh.place = heldPlace{moving: true}
			if old, ok := h.inTransitOf(l.ShipID); ok {
				sh.place = old
			}
		} else {
			sh.cost, sh.time = l.TransferPrice, l.TransferTime
		}
		out = append(out, sh)
	}
	h.ships = out
	h.listed, h.listAt, h.changes = true, e.At, 0
	h.quotedTo = listStation{system: e.System, station: e.StationName, market: e.MarketID}
}

// listedShip returns a ship of a list, at a place, and keeps the name and the
// display name the list gives it. The name means what shipNames.with says; an
// entry with no name key changes nothing, because how the game lists a named
// ship at the list's own station has not been seen.
func (c *commanderState) listedShip(s *State, l ListedShip, place heldPlace) storedShip {
	code := gamedata.Normalize(l.TypeCode)
	s.nameType(code, l.TypeName)
	if l.Name.Given {
		c.names[l.ShipID] = c.names[l.ShipID].with(l.Name, Opt[string]{})
	}
	return storedShip{id: l.ShipID, code: code, written: l.TypeCode, place: place, value: l.Value}
}

// typeOf returns the code of the type of a ship, in normal form and as the
// journal wrote it: the line's, when it gives one; otherwise the ship
// flown's, when it is that ship; otherwise the one held for it in storage.
func (c *commanderState) typeOf(id ShipID, line Opt[string]) (code, written string) {
	if line.Given && line.Value != "" {
		return gamedata.Normalize(line.Value), line.Value
	}
	if c.ship.known && c.ship.id == Some(id) {
		return c.ship.code, c.ship.written
	}
	if i := c.storedShips.index(id); i >= 0 {
		return c.storedShips.ships[i].code, c.storedShips.ships[i].written
	}
	return "", ""
}

// oldShip applies what a swap or a purchase says of the ship flown before:
// stored at the line's market, in the system the player is in, or sold. It
// says whether the line said either.
func (c *commanderState) oldShip(store Opt[ShipID], storeCode Opt[string], sell Opt[ShipID], market Opt[MarketID]) bool {
	h := &c.storedShips
	switch {
	case store.Given:
		sh := storedShip{id: store.Value, place: heldPlace{system: c.system(), market: c.marketOr(market)}}
		sh.code, sh.written = c.typeOf(store.Value, storeCode)
		h.put(sh)
		return true
	case sell.Given:
		h.remove(sell.Value)
		return true
	}
	return false
}

// switchedStorage applies to the stored ships a switch to another ship, before
// the ship flown changes: the ship taken out leaves storage, and the ship
// flown before is stored or sold as the line says. A ShipyardNew line says
// nothing of the ship flown before: its purchase line did.
func (c *commanderState) switchedStorage(e ShipSwitched) {
	out := c.storedShips.remove(e.ShipID)
	if c.oldShip(e.StoreShipID, e.StoreOldShip, e.SellShipID, e.MarketID) || out {
		c.storedShips.changes++
	}
}

// storedShipsEvent applies a line that changes the stored ships alone: a
// list, a purchase, a sale, a transfer and a redemption.
func (c *commanderState) storedShipsEvent(s *State, e Event) {
	h := &c.storedShips
	switch e := e.(type) {
	case StoredShipsListed:
		c.listShips(s, e)
	case ShipBought:
		if c.oldShip(e.StoreShipID, e.StoreOldShip, e.SellShipID, e.MarketID) {
			h.changes++
		}
	case ShipSold:
		h.remove(e.ShipID)
		h.changes++
	case ShipTransferStarted:
		i := h.index(e.ShipID)
		if i < 0 {
			sh := storedShip{id: e.ShipID}
			sh.code, sh.written = c.typeOf(e.ShipID, e.TypeCode)
			h.ships = append(h.ships, sh)
			i = len(h.ships) - 1
		}
		sh := &h.ships[i]
		sh.place = heldPlace{system: c.system(), market: c.marketOr(e.MarketID), moving: true}
		if e.TransferTime.Given {
			sh.place.arrives = Some(e.At.Add(time.Duration(e.TransferTime.Value) * time.Second))
		}
		sh.cost, sh.time = Opt[int64]{}, Opt[int64]{}
		h.changes++
	case ShipRedeemed:
		code := gamedata.Normalize(e.TypeCode)
		s.nameType(code, e.TypeName)
		h.put(storedShip{id: e.ShipID, code: code, written: e.TypeCode,
			place: heldPlace{system: c.system(), market: c.marketOr(Opt[MarketID]{})}})
		h.changes++
	}
}

// nameType keeps a display name the journal gave for a ship type's code.
func (s *State) nameType(code string, name Opt[string]) {
	if name.Given && name.Value != "" {
		s.typeNames[code] = name.Value
	}
}

// typeName returns the latest display name the journal gave for a ship
// type's code, or the code as the journal wrote it when it gave none.
func (s *State) typeName(code, written string) string {
	if n := s.typeNames[code]; n != "" {
		return n
	}
	return written
}

// StoredShips returns the current commander's stored ships, as they stand at
// now, the clock a ship's arrival is judged by. The ship flown is left out.
// When no list is held for them, they are not found, for the reason the walk
// back ended: the game never writes the list at a login, so a login still
// arriving is no reason. A replay reads it one event at a time: just before a
// list line, it is the ships the server held then.
func (s *State) StoredShips(now time.Time) StoredShips {
	c := s.current
	if c == nil || !c.storedShips.listed {
		return StoredShips{Known: s.missing}
	}
	h := &c.storedShips
	out := StoredShips{
		Known:            KnownYes,
		ListedAt:         h.listAt,
		QuotedTo:         h.quotedTo.view(s),
		ChangesSinceList: h.changes,
		Ships:            make([]StoredShip, 0, len(h.ships)),
	}
	for _, sh := range h.ships {
		if c.ship.known && c.ship.id == Some(sh.id) {
			continue
		}
		n := c.names[sh.id]
		v := StoredShip{
			TypeCode: sh.code, TypeName: s.typeName(sh.code, sh.written), ID: sh.id,
			Name: n.name, Ident: n.ident, Place: sh.place.at(s, now),
			TransferCost: sh.cost, TransferTime: sh.time, Value: sh.value,
		}
		if v.Place.InTransit {
			v.TransferCost, v.TransferTime = Opt[int64]{}, Opt[int64]{}
		}
		if l := c.loadouts[sh.id]; l != nil && l.figures.Rebuy.Given {
			v.Rebuy, v.RebuyAsOf = l.figures.Rebuy, Some(l.at)
		}
		out.Ships = append(out.Ships, v)
	}
	slices.SortStableFunc(out.Ships, compareStoredShips)
	return out
}

// storedShipsListed says whether a list of stored ships is held for the
// current commander.
func (s *State) storedShipsListed() bool {
	return s.current != nil && s.current.storedShips.listed
}

// compareStoredShips orders stored ships: those at a station first, by
// system, station name and market; then those in transit, by arrival; then
// by type and id.
func compareStoredShips(a, b StoredShip) int {
	return cmp.Or(
		comparePlaces(a.Place, b.Place),
		cmp.Compare(a.TypeName, b.TypeName),
		cmp.Compare(a.ID, b.ID),
	)
}

// StoredShipWarnings returns the warnings of the stored ships an answer
// shows: how many are at a station the journal has not named.
func StoredShipWarnings(shown []StoredShip) []Warning {
	places := make([]StoredPlace, len(shown))
	for i, sh := range shown {
		places[i] = sh.Place
	}
	return storedWarningsOf(places)
}
