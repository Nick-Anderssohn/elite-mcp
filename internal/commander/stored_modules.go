package commander

import (
	"cmp"
	"math"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// The modules the player has in storage, and the rules that keep them
// between the game's own lists. The game writes the list only when the player
// opens outfitting, never at a login, so the walk back finds it in whichever
// file last held one. Each rule is a row of docs/plan-milestone-2.md, section
// 5.4 ("Stored ships and stored modules"), or of the fleet cycle's plan; the
// starting specification is the table of docs/research/ed-mcp-journal-
// handling.md, section 11, written here in this project's own words:
//
//   - A list replaces everything held. Each module has its code, its storage
//     slot, where it is (a system and a market id) or that it is in transit,
//     the cost and time of a transfer, whether it is hot, and its blueprint,
//     grade and progress when the list gives them. The list states no
//     experimental effect: an engineered module's effect is not known.
//   - A module the list names as in transit keeps the arrival time and place
//     the server held for it, matched on storage slot and code. The list
//     itself gives neither.
//   - A store, and each module of a mass store, adds the module at the line's
//     market, in the system the player is in. It has no storage slot until
//     the next list.
//   - A purchase that names a stored module stores the module that was in
//     the slot, at the line's market. In outfitting a swap is this one line;
//     no store line follows.
//   - A purchase into storage adds a module with no engineering.
//   - A retrieval removes the module retrieved, then stores the module it
//     replaced, when the line names one.
//   - A retrieval names no storage slot. The module removed is one of that
//     code at the player's station; among several alike, the one whose
//     blueprint, grade and progress equal the line's.
//   - A module that came with a redeemed ship is not stored when a retrieval
//     replaces it: the game discards it. Such a module is one still in the
//     slot it had in the first loadout the game wrote for a ship that a
//     ShipRedeemed line named. A purchase that names a stored module stores
//     it, whatever ship it came with.
//   - A remote sale removes the module with the line's storage slot, or, when
//     no module held has that slot, one of that code stored since the last
//     list.
//   - A fetch puts the module in transit. It arrives at the station the
//     player is at when the line is written, TransferTime seconds later.
//     Until the clock has passed that time it is in transit, with its
//     arrival time; at that very second it is still in transit.
//   - A stored module takes the engineering of the slot it came from, as the
//     server held it: blueprint, grade, progress and experimental effect.
//     Where the slot's engineering was not known, the stored module's is not
//     known either. Where no loadout held shows that module in that slot, it
//     takes what the line gives: a store line's blueprint, grade and
//     progress, with the effect not known; and nothing from a line that
//     gives none, so its engineering is not known.
//   - A roll, a swap between two slots, and the sale of a module out of a
//     slot change nothing in storage.
//   - A transfer cost and time are those of the last list, quoted to the
//     station where that list was written. A module stored since then has
//     neither, and nor has one sent for since.
//
// The lines are applied whether a list is held or not: a list replaces
// everything, but a fetch before it gives the arrival of a module it names
// as in transit. A stored module's modified values are never held: no list
// states them.
//
// Module codes are compared in their normal form (gamedata.Normalize). The
// stored modules are kept by commander, as every part of the state is.

// StoredModule is one stored module, as a view shows it.
type StoredModule struct {
	// Code is the module's code, in normal form.
	Code string
	// Module is what gamedata's tables say about Code; InTable is false when
	// no table holds it, and Module then holds only the code.
	Module  gamedata.Module
	InTable bool
	// StorageSlot is the game's number for the module's place in storage,
	// from the last list; not given for a module stored since.
	StorageSlot Opt[int]
	Place       StoredPlace
	// TransferCost, in credits, and TransferTime, in seconds, are the last
	// list's figures for a transfer to the station where it was written. Not
	// given for a module stored or sent for since, nor for one the list named
	// as in transit.
	TransferCost Opt[int64]
	TransferTime Opt[int64]
	Hot          bool
	// Engineering is the module's blueprint, grade and progress (Known) and
	// its experimental effect (EffectKnown). Values is always empty and
	// ValuesKnown zero: a stored module's modified values are never held.
	Engineering FittedEngineering
}

// StoredModules is the modules the player has in storage: the game's last
// list, with every line since applied. Its values are set only when Known is
// KnownYes, which is once a list has been read.
type StoredModules struct {
	Known Known
	// ListedAt is the time of the game's last list.
	ListedAt time.Time
	// QuotedTo is the station where the last list was written: every
	// transfer cost and time is for a transfer to it.
	QuotedTo Station
	// ChangesSinceList is how many lines since the last list changed what
	// is stored.
	ChangesSinceList int
	// Modules is every module stored: those at a station first, by system,
	// station and market; then those in transit; each by name, code and
	// storage slot.
	Modules []StoredModule
}

// StoredModulesView answers what modules the player has in storage, and
// where. Its Meta carries no warning about a stored module: an answer adds
// StoredModuleWarnings of the modules it shows.
type StoredModulesView struct {
	Meta
	StoredModules StoredModules
}

// heldStoredModules is one commander's stored modules: the last list, with
// every line since applied.
type heldStoredModules struct {
	listed   bool
	listAt   time.Time
	quotedTo struct {
		system, station Opt[string]
		market          Opt[MarketID]
	}
	changes int
	modules []storedModule
}

// storedModule is what is held of one stored module.
type storedModule struct {
	code  string // in normal form
	slot  Opt[int]
	place heldPlace
	cost  Opt[int64]
	time  Opt[int64]
	hot   bool
	eng   FittedEngineering // with no modified values
}

// list applies a list of stored modules: it replaces everything held. A
// module it names as in transit keeps the arrival and place held for the
// module of that storage slot and code.
func (h *heldStoredModules) list(e StoredModulesListed) {
	out := make([]storedModule, 0, len(e.Items))
	for _, it := range e.Items {
		m := storedModule{
			code: gamedata.Normalize(it.Name),
			slot: it.StorageSlot,
			hot:  it.Hot.Value,
			eng:  engineeringOfStore(Some(it.Engineering)),
		}
		if it.InTransit.Value {
			m.place = heldPlace{moving: true}
			if old, ok := h.inTransitOf(m.slot, m.code); ok {
				m.place = old
			}
		} else {
			m.place = heldPlace{system: it.System, market: it.MarketID}
			m.cost, m.time = it.TransferCost, it.TransferTime
		}
		out = append(out, m)
	}
	h.modules = out
	h.listed, h.listAt, h.changes = true, e.At, 0
	h.quotedTo.system, h.quotedTo.station, h.quotedTo.market = e.System, e.StationName, e.MarketID
}

// inTransitOf returns the place held for the module of a storage slot and a
// code that a fetch sent on its way, with its arrival.
func (h *heldStoredModules) inTransitOf(slot Opt[int], code string) (heldPlace, bool) {
	if !slot.Given {
		return heldPlace{}, false
	}
	for _, m := range h.modules {
		if m.slot == slot && m.code == code && m.place.moving && m.place.arrives.Given {
			return m.place, true
		}
	}
	return heldPlace{}, false
}

// add stores a module, with no storage slot and no transfer quote.
func (h *heldStoredModules) add(m storedModule) { h.modules = append(h.modules, m) }

// remove takes the module at i out of storage.
func (h *heldStoredModules) remove(i int) { h.modules = slices.Delete(h.modules, i, i+1) }

// bySlotOrCode returns the index of the module of a storage slot, or, when
// none held has that slot, of the first of that code stored since the last
// list; -1 when there is neither.
func (h *heldStoredModules) bySlotOrCode(slot int, code string) int {
	if i := slices.IndexFunc(h.modules, func(m storedModule) bool { return m.slot == Some(slot) }); i >= 0 {
		return i
	}
	code = gamedata.Normalize(code)
	return slices.IndexFunc(h.modules, func(m storedModule) bool { return !m.slot.Given && m.code == code })
}

// sold applies a remote sale.
func (h *heldStoredModules) sold(e StoredModuleSold) {
	if i := h.bySlotOrCode(e.StorageSlot, e.SellItem); i >= 0 {
		h.remove(i)
	}
}

// fetched applies a fetch: the module is on its way to the station the
// player is at, where it arrives TransferTime seconds after the line. Its
// transfer quote no longer applies.
func (h *heldStoredModules) fetched(e StoredModuleFetched, system Opt[string], market Opt[MarketID]) {
	i := h.bySlotOrCode(e.StorageSlot, e.StoredItem)
	if i < 0 {
		return
	}
	m := &h.modules[i]
	m.place = heldPlace{system: system, market: market, moving: true}
	if e.TransferTime.Given {
		m.place.arrives = Some(e.At.Add(time.Duration(e.TransferTime.Value) * time.Second))
	}
	m.cost, m.time = Opt[int64]{}, Opt[int64]{}
}

// retrieved removes the module a retrieval took out of storage: one of its
// code at the station of the market, judged at the line's time; among
// several alike, the first whose blueprint, grade and progress equal the
// line's, and otherwise the first. With no market known, every module of
// that code is a candidate.
func (h *heldStoredModules) retrieved(e ModuleRetrieved, market Opt[MarketID]) {
	code := gamedata.Normalize(e.RetrievedItem)
	best := -1
	for i, m := range h.modules {
		if m.code != code || m.place.inTransitAt(e.At) {
			continue
		}
		if market.Given && m.place.market != market {
			continue
		}
		if sameStoredEngineering(m.eng, e.Engineering) {
			best = i
			break
		}
		if best < 0 {
			best = i
		}
	}
	if best >= 0 {
		h.remove(best)
	}
}

// sameStoredEngineering says whether a module's engineering, when known,
// is the blueprint, grade and progress a line gives.
func sameStoredEngineering(held FittedEngineering, line StoredEngineering) bool {
	if held.Known != KnownYes {
		return false
	}
	if gamedata.Normalize(held.Blueprint.Value) != gamedata.Normalize(line.Blueprint.Value) {
		return false
	}
	if line.Blueprint.Value == "" {
		return true
	}
	return held.Grade == line.Level && sameProgress(held.Progress, line.Quality)
}

// sameProgress says whether two progresses are both not given, or equal to
// within one part in a million.
func sameProgress(a, b Opt[float64]) bool {
	if a.Given != b.Given {
		return false
	}
	return !a.Given || math.Abs(a.Value-b.Value) <= 1e-6
}

// engineeringOfStore returns the engineering a list or a store line gives a
// module: its blueprint, grade and progress, and an effect not known; or no
// engineering, when the line names no blueprint. A line that gives nothing
// (not given) leaves the engineering not known.
func engineeringOfStore(o Opt[StoredEngineering]) FittedEngineering {
	if !o.Given {
		return FittedEngineering{Known: NotKnownSinceAChange, EffectKnown: NotKnownSinceAChange}
	}
	e := o.Value
	if !e.Blueprint.Given || e.Blueprint.Value == "" {
		return FittedEngineering{Known: KnownYes, EffectKnown: KnownYes}
	}
	return FittedEngineering{
		Known: KnownYes, Blueprint: e.Blueprint, Grade: e.Level, Progress: e.Quality,
		EffectKnown: NotKnownSinceAChange,
	}
}

// withoutValues returns a slot's engineering as a stored module holds it:
// with no modified values.
func withoutValues(e FittedEngineering) FittedEngineering {
	e.Values, e.ValuesKnown = nil, 0
	return e
}

// storeFromSlot returns a module stored out of a slot of a ship: with the
// engineering of the slot as held, when the loadout held shows that module
// in it, and otherwise with what the line gives.
func (c *commanderState) storeFromSlot(ship Opt[ShipID], slot, code string, line Opt[StoredEngineering], hot bool, market Opt[MarketID]) storedModule {
	m := storedModule{
		code:  gamedata.Normalize(code),
		place: heldPlace{system: c.system(), market: c.marketOr(market)},
		hot:   hot,
		eng:   engineeringOfStore(line),
	}
	if l := c.loadoutOf(ship); l != nil {
		if i := l.find(slot); i >= 0 && l.slots[i].Code == m.code {
			m.eng = withoutValues(l.slots[i].Engineering)
		}
	}
	return m
}

// marketOr returns market when given, and otherwise the market of the
// station the player is at.
func (c *commanderState) marketOr(market Opt[MarketID]) Opt[MarketID] {
	if market.Given {
		return market
	}
	_, m := c.dockedAt()
	return m
}

// loadoutOf returns the loadout held for a ship, or for the ship flown when
// none is named; nil when none is held.
func (c *commanderState) loadoutOf(ship Opt[ShipID]) *heldLoadout {
	if !ship.Given {
		ship = c.ship.id
	}
	if !ship.Given {
		return nil
	}
	return c.loadouts[ship.Value]
}

// storageEvent applies to the stored modules a line that also changes a
// slot: a purchase that names a stored module, a store, a mass store and a
// retrieval. It runs before the line patches the loadout, so that a stored
// module takes the engineering its slot had. It also keeps, for a redeemed
// ship, which slots still hold the module they came with. Every other event
// changes nothing here.
func (c *commanderState) storageEvent(e Event) {
	h := &c.storedModules
	switch e := e.(type) {
	case ModuleBought:
		if s := e.StoredItem; s.Given && s.Value != "" && s.Value != EmptyItem {
			h.add(c.storeFromSlot(e.ShipID, e.Slot, s.Value, Opt[StoredEngineering]{}, false, e.MarketID))
			h.changes++
		}
		c.moved(e.ShipID, e.Slot)
	case ModuleSold:
		c.moved(e.ShipID, e.Slot)
	case ModulesSwapped:
		c.moved(e.ShipID, e.FromSlot)
		c.moved(e.ShipID, e.ToSlot)
	case ModuleStored:
		h.add(c.storeFromSlot(e.ShipID, e.Slot, e.StoredItem, Some(e.Engineering), e.Hot.Value, e.MarketID))
		h.changes++
		c.moved(e.ShipID, e.Slot)
	case ModulesStored:
		for _, it := range e.Items {
			h.add(c.storeFromSlot(e.ShipID, it.Slot, it.Name, Some(it.Engineering), it.Hot.Value, e.MarketID))
			c.moved(e.ShipID, it.Slot)
		}
		h.changes++
	case ModuleRetrieved:
		h.retrieved(e, c.marketOr(e.MarketID))
		if s := e.SwapOutItem; s.Given && s.Value != "" && s.Value != EmptyItem && !c.cameWithRedeemedShip(e.ShipID, e.Slot) {
			h.add(c.storeFromSlot(e.ShipID, e.Slot, s.Value, Opt[StoredEngineering]{}, false, e.MarketID))
		}
		h.changes++
		c.moved(e.ShipID, e.Slot)
	}
}

// storedModulesEvent applies a line that changes the stored modules alone:
// a list, a remote sale, a fetch and a purchase into storage.
func (c *commanderState) storedModulesEvent(e Event) {
	h := &c.storedModules
	switch e := e.(type) {
	case StoredModulesListed:
		h.list(e)
	case StoredModuleSold:
		h.sold(e)
		h.changes++
	case StoredModuleFetched:
		system, market := c.dockedAt()
		h.fetched(e, system, market)
		h.changes++
	case ModuleBoughtIntoStorage:
		h.add(storedModule{
			code:  gamedata.Normalize(e.BuyItem),
			place: heldPlace{system: c.system(), market: c.marketOr(e.MarketID)},
			eng:   FittedEngineering{Known: KnownYes, EffectKnown: KnownYes},
		})
		h.changes++
	}
}

// redeemed notes a ship a ShipRedeemed line named: the modules of its first
// loadout line came with it.
func (c *commanderState) redeemed(id ShipID) {
	if c.awaitingFirstLoadout == nil {
		c.awaitingFirstLoadout = map[ShipID]bool{}
	}
	c.awaitingFirstLoadout[id] = true
}

// firstLoadout applies a loadout line of a ship whose first loadout since it
// was redeemed has not come: each slot it fills holds the module the ship
// came with.
func (c *commanderState) firstLoadout(e ShipSeen) {
	if !c.awaitingFirstLoadout[e.ShipID] {
		return
	}
	delete(c.awaitingFirstLoadout, e.ShipID)
	slots := map[string]bool{}
	for _, m := range e.Modules.Value {
		slots[gamedata.Normalize(m.Slot)] = true
	}
	if c.cameWith == nil {
		c.cameWith = map[ShipID]map[string]bool{}
	}
	c.cameWith[e.ShipID] = slots
}

// cameWithRedeemedShip says whether a slot of a ship, or of the ship flown
// when none is named, still holds the module it had in the first loadout of
// a redeemed ship.
func (c *commanderState) cameWithRedeemedShip(ship Opt[ShipID], slot string) bool {
	if !ship.Given {
		ship = c.ship.id
	}
	return ship.Given && c.cameWith[ship.Value][gamedata.Normalize(slot)]
}

// moved notes that the module a slot held left it: the slot no longer holds
// a module a redeemed ship came with.
func (c *commanderState) moved(ship Opt[ShipID], slot string) {
	if !ship.Given {
		ship = c.ship.id
	}
	if ship.Given {
		delete(c.cameWith[ship.Value], gamedata.Normalize(slot))
	}
}

// StoredModules returns the current commander's stored modules, as they stand
// at now, the clock a module's arrival is judged by. When no list is held for
// them, they are not found, for the reason the walk back ended: the game
// never writes the list at a login, so a login still arriving is no reason. A
// replay reads it one event at a time: just before a list line, it is the
// modules the server held then.
func (s *State) StoredModules(now time.Time) StoredModules {
	c := s.current
	if c == nil || !c.storedModules.listed {
		return StoredModules{Known: s.missing}
	}
	h := &c.storedModules
	out := StoredModules{
		Known:            KnownYes,
		ListedAt:         h.listAt,
		QuotedTo:         Station{System: h.quotedTo.system, Name: h.quotedTo.station, MarketID: h.quotedTo.market},
		ChangesSinceList: h.changes,
		Modules:          make([]StoredModule, len(h.modules)),
	}
	for i, m := range h.modules {
		v := StoredModule{
			Code: m.code, StorageSlot: m.slot, Place: m.place.at(s, now),
			TransferCost: m.cost, TransferTime: m.time, Hot: m.hot, Engineering: m.eng,
		}
		v.Module, v.InTable = gamedata.ModuleByCode(m.code)
		if v.Place.InTransit {
			v.TransferCost, v.TransferTime = Opt[int64]{}, Opt[int64]{}
		}
		out.Modules[i] = v
	}
	slices.SortStableFunc(out.Modules, compareStoredModules)
	return out
}

// storedModulesListed says whether a list of stored modules is held for the
// current commander.
func (s *State) storedModulesListed() bool {
	return s.current != nil && s.current.storedModules.listed
}

// compareStoredModules orders stored modules: those at a station first, by
// system, station name and market; then those in transit, by arrival; then
// by name, code and storage slot.
func compareStoredModules(a, b StoredModule) int {
	return cmp.Or(
		comparePlaces(a.Place, b.Place),
		cmp.Compare(moduleName(a), moduleName(b)),
		cmp.Compare(a.Code, b.Code),
		cmp.Compare(a.StorageSlot.Value, b.StorageSlot.Value),
	)
}

// moduleName is a module's English name, or its code when no table holds
// it.
func moduleName(m StoredModule) string {
	if m.InTable {
		return m.Module.Name
	}
	return m.Code
}

// comparePlaces orders places: at a station first, by system, station name
// and market; then in transit, by arrival, those with none last.
func comparePlaces(a, b StoredPlace) int {
	if a.InTransit != b.InTransit {
		if a.InTransit {
			return 1
		}
		return -1
	}
	if a.InTransit {
		if a.ArrivesAt.Given != b.ArrivesAt.Given {
			if a.ArrivesAt.Given {
				return -1
			}
			return 1
		}
		if c := a.ArrivesAt.Value.Compare(b.ArrivesAt.Value); c != 0 {
			return c
		}
	}
	return cmp.Or(
		cmp.Compare(a.Station.System.Value, b.Station.System.Value),
		cmp.Compare(a.Station.Name.Value, b.Station.Name.Value),
		cmp.Compare(a.Station.MarketID.Value, b.Station.MarketID.Value),
	)
}

// StoredModuleWarnings returns the warnings of the stored modules an answer
// shows: how many have a code no table holds, how many are at a station the
// journal has not named, and how many have engineering that is not known.
func StoredModuleWarnings(shown []StoredModule) []Warning {
	var w []Warning
	notInTable, notKnown := 0, 0
	places := make([]StoredPlace, len(shown))
	for i, m := range shown {
		places[i] = m.Place
		if !m.InTable {
			notInTable++
		}
		if m.Engineering.Known != KnownYes {
			notKnown++
		}
	}
	if notInTable > 0 {
		w = append(w, Warning{Kind: WarnModuleNotInTable, Count: notInTable})
	}
	w = append(w, storedWarningsOf(places)...)
	if notKnown > 0 {
		w = append(w, Warning{Kind: WarnStoredEngineeringNotKnown, Count: notKnown})
	}
	return w
}
