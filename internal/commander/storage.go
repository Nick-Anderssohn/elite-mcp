package commander

import (
	"strings"
	"time"
)

// What the stored ships and the stored modules share: the limits of a page,
// the names of the stations the journal has named, and where a stored thing
// is. The rules, each a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4
// ("Stored ships and stored modules"), or of the fleet cycle's plan:
//
//   - A list of stored ships or modules gives a ship or a module stored
//     elsewhere a system and a market id, and no station name.
//   - The name of every station a line names together with its market id is
//     kept, by that id: on a docking, on a login while docked, at the head of
//     each of the two lists, and on every other line that names both. A
//     stored ship or module shows its station's name only when its market id
//     is among them. No table of stations is bundled, and no outside source
//     is asked. The two stored questions read every journal file inside the
//     look-back, so a station is named whenever a file inside it names it.
//   - A market id is never shown in place of a name.
//   - The display text the journal last gave a station's name is kept, by
//     that name with capitals set aside, from every Docked, Located and
//     Undocked that gives a name and a display text: a fact of the game, as
//     the display name of a ship type is. Every station name a view shows goes
//     through stationShown, which gives the text kept for the name, or else
//     the name: the station the player is at, a mission's origin and
//     destination, a stored ship's or module's station and the station at the
//     head of each list. What is held, compared and kept by market id is the
//     name as the plain key gives it; the text changes what a view shows, and
//     nothing else. No question reads further back for a text.
//   - A ship or module in transit is in transit until the clock has passed
//     its arrival; at that very second it is still in transit. Its arrival
//     is known only when the server held the line that sent for it.

// DefaultStoredRows and MaxStoredRows are the default and the largest number
// of rows of one page of stored ships or stored modules. MaxStoredRows was
// set as the most rows whose largest answer, every field present and every
// name at its longest, fit the result budget of 45,000 characters the tools
// then had, with room to spare: a page of 100 stored modules did not. The
// budget has been raised since, and the page was not raised with it. Each
// tool's budget test checks a full page.
const (
	DefaultStoredRows = 50
	MaxStoredRows     = 50
)

// Station is a station a list or a stored thing names: its system, its name
// and its market id, each when known.
type Station struct {
	System Opt[string]
	// Name is the station's name, given only when a journal line named it
	// with MarketID.
	Name     Opt[string]
	MarketID Opt[MarketID]
}

// listStation is the station at the head of a list of stored ships or
// modules, as the line gives it: where the list was written, and so where
// every transfer quote of the list is to.
type listStation struct {
	system, station Opt[string]
	market          Opt[MarketID]
}

// view returns the station as a view shows it, with the name the list's own
// head gave, as shown.
func (l listStation) view(s *State) Station {
	return Station{System: l.system, Name: s.stationShownOpt(l.station), MarketID: l.market}
}

// StoredPlace is where a stored ship or module is. In transit, Station is
// where it is going, when the line that sent for it was held, and nothing
// otherwise.
type StoredPlace struct {
	InTransit bool
	// ArrivesAt is the time a ship or module in transit arrives, given when
	// the line that sent for it was held.
	ArrivesAt Opt[time.Time]
	Station   Station
}

// heldPlace is where a stored thing is, as held: its system and market, and
// whether it is moving. A thing moving with an arrival arrives at that time
// at its system and market; one moving with none is in transit to a place
// not known.
type heldPlace struct {
	system  Opt[string]
	market  Opt[MarketID]
	moving  bool
	arrives Opt[time.Time]
}

// inTransitAt says whether the thing is in transit at now: it is moving, and
// the clock has not passed its arrival, or no arrival is known.
func (p heldPlace) inTransitAt(now time.Time) bool {
	return p.moving && (!p.arrives.Given || !now.After(p.arrives.Value))
}

// at returns where the thing is at now, with the name the journal gave its
// station.
func (p heldPlace) at(s *State, now time.Time) StoredPlace {
	out := StoredPlace{InTransit: p.inTransitAt(now)}
	if out.InTransit {
		out.ArrivesAt = p.arrives
	}
	out.Station = s.station(p.system, p.market)
	return out
}

// station returns a station by its system and market, with the name the
// journal gave that market, as shown.
func (s *State) station(system Opt[string], market Opt[MarketID]) Station {
	st := Station{System: system, MarketID: market}
	if market.Given {
		st.Name = s.stationShownOpt(s.StationName(market.Value))
	}
	return st
}

// StationName returns the name the journal gave the station of a market id,
// not given when no line applied has named it.
func (s *State) StationName(id MarketID) Opt[string] {
	if n, ok := s.stations[id]; ok {
		return Some(n)
	}
	return Opt[string]{}
}

// nameStation keeps the name of a station a line names with its market id.
func (s *State) nameStation(name Opt[string], id Opt[MarketID]) {
	if name.Given && name.Value != "" && id.Given {
		s.stations[id.Value] = name.Value
	}
}

// textStation keeps the display text a line gives a station's name, by that
// name with capitals set aside.
func (s *State) textStation(name, text Opt[string]) {
	if name.Given && name.Value != "" && text.Given && text.Value != "" {
		s.stationTexts[strings.ToLower(name.Value)] = text.Value
	}
}

// stationShown returns a station's name as a view shows it: the display text
// the journal last gave that name, or else the name as held.
func (s *State) stationShown(name string) string {
	if t, ok := s.stationTexts[strings.ToLower(name)]; ok && name != "" {
		return t
	}
	return name
}

// stationShownOpt is stationShown for a name that may not be given.
func (s *State) stationShownOpt(name Opt[string]) Opt[string] {
	if !name.Given {
		return name
	}
	return Some(s.stationShown(name.Value))
}

// nameStations keeps the station an event names together with its market
// id: every event that can name both. It also keeps the display text of a
// station's name, from the three lines that can give one, and the
// government of a station's market, from the three that can give one
// (trades.go).
func (s *State) nameStations(e Event) {
	switch e := e.(type) {
	case Docked:
		s.nameStation(Some(e.StationName), e.MarketID)
		s.textStation(Some(e.StationName), e.StationText)
		s.keepGovernment(e.MarketID, e.StationGovernment)
	case Undocked:
		s.nameStation(e.StationName, e.MarketID)
		s.textStation(e.StationName, e.StationText)
	case Located:
		s.nameStation(e.StationName, e.MarketID)
		s.textStation(e.StationName, e.StationText)
		s.keepGovernment(e.MarketID, e.StationGovernment)
	case CarrierJumped:
		s.nameStation(e.StationName, e.MarketID)
		s.keepGovernment(e.MarketID, e.StationGovernment)
	case Boarded:
		s.nameStation(e.StationName, e.MarketID)
	case Disembarked:
		s.nameStation(e.StationName, e.MarketID)
	case StoredShipsListed:
		s.nameStation(e.StationName, e.MarketID)
	case StoredModulesListed:
		s.nameStation(e.StationName, e.MarketID)
	}
}

// atStation says whether the player is at a station: docked at it, or on
// foot in it, the station held as the place rules set and clear it.
func (c *commanderState) atStation() bool {
	return (c.place.Docked || c.place.OnFoot) && c.station != ""
}

// dockedAt returns the system and the market of the station the player is
// at, docked or on foot in it (atStation); neither is given elsewhere.
func (c *commanderState) dockedAt() (system Opt[string], market Opt[MarketID]) {
	if !c.atStation() {
		return system, market
	}
	if c.hasPlace {
		system = Some(c.place.System)
	}
	return system, c.market
}

// system returns the system the player is in, when known.
func (c *commanderState) system() Opt[string] {
	if !c.hasPlace {
		return Opt[string]{}
	}
	return Some(c.place.System)
}

// storedWarningsOf counts, among the stored ships or modules shown, those at
// a station the journal has not named: each shown by its system alone.
func storedWarningsOf(places []StoredPlace) []Warning {
	n := 0
	for _, p := range places {
		if p.Station.MarketID.Given && !p.Station.Name.Given {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []Warning{{Kind: WarnStationNotNamed, Count: n}}
}
