package commander

import (
	"cmp"
	"slices"
	"strings"
	"time"
)

// The signals of the system the player is in, contracts 1 to 3 of the plan
// of cycle 32: the event of an FSSSignalDiscovered line, the closed list of
// the signal types the server knows, the rule that says for which types a
// signal's name is read, and the rules that keep the signals.
//
// A carrier's name is another player's choice, so it is never read: a name
// is read only for a type the server knows not to be a carrier's, a type on
// the closed list that is neither FleetCarrier nor SquadronCarrier. A line
// whose type the list lacks, or that has no type, gives no name either.
// journal asks SignalNameRead and holds no list of its own.
//
// The game writes the signals of a system as a list just before the line
// that places the player there (a Location, an FSDJump), or before a
// discovery scan or the end of supercruise, with that system's address; and
// it writes a list again, the same signals once more. So a signal line's own
// address, never the place held, says whose it is. Each commander keeps two
// sets of signals, each of one system, by its address: the list, the signals
// of the system the player is in; and the batch ahead, the lines the game
// wrote for a system it has not placed the player in yet. The rules:
//
//   - A place line is a Located, a Jumped or a CarrierJumped. The system
//     since the login is the address and name of the last place line applied
//     since the commander's last Login; there is none until one is applied.
//   - A Login empties the list and the batch ahead, and the list then counts
//     from the login's time. It is the one part of the state a login
//     empties: the place held from before a login is not the signals'
//     system, and a list a day old would read as today's.
//   - A signal line whose address is that of the system since the login goes
//     into the list. Any other goes into the batch ahead, which is of one
//     address: a line of another address starts it anew.
//   - The first place line since a login, or a place line of another address
//     than the system since the login, makes its system the list's: the list
//     becomes the batch ahead when the batch is of that address, and is empty
//     otherwise. After the first place line since a login the list still
//     counts from the login's time; after any other, from that line's time.
//   - A place line of the address of the system since the login keeps the
//     list, and takes the name the line gives.
//   - Every place line leaves the batch ahead empty.
//   - A signal line with no address or no type changes nothing, and no other
//     event changes the signals: not a death, a docking, nor the end of a
//     login.
//   - A line of type USS, an unidentified signal source, is a row of its own,
//     with its expiry: the line's time plus its seconds left, none when the
//     line gives no seconds left, or seconds below zero or above those of a
//     hundred years. Every other line is counted into the row of its type and
//     name, or of its type alone when it has no name; the row's count is the
//     largest number of its lines whose time is one and the same second, so
//     a list written again counts once, and a list split over two seconds
//     gives the larger part, never the sum. The game's line does not tell two
//     signals of one type and name apart.
//   - The list and the batch ahead each hold at most MaxSignalsHeld rows. A
//     line that would add a row to a full one is not held, and is counted; a
//     full one still counts lines into the rows it holds, and nothing is
//     dropped to make room. The count goes with the batch when it becomes the
//     list.
//
// The signals are kept by commander, as every part of the state is.

// MaxSignalsHeld is the most rows the list of signals holds, and the most the
// batch ahead holds. The largest list the owner's journals held had 35.
const MaxSignalsHeld = 200

// DefaultSignalRows and MaxSignalRows are the default and the largest number
// of rows of one page of signals.
const (
	DefaultSignalRows = 50
	MaxSignalRows     = 50
)

// signalUSS is the signal type of an unidentified signal source, each line
// of which is a row of its own.
const signalUSS = "USS"

// SignalDiscovered is an FSSSignalDiscovered line: the game listed one signal
// of a system. It requires its time alone; every other part is given only
// when the line gives it, and a key whose value is not of its type is not
// given. A text that is empty or only spaces is not given.
type SignalDiscovered struct {
	Stamp
	Address Opt[SystemAddress] // SystemAddress: the system the signal is of
	Type    Opt[string]        // SignalType: the game's word, as written
	// Name is SignalName_Localised, the game's English text, or SignalName
	// when the line has no such text. It is never given for a type that
	// SignalNameRead refuses: a carrier's, one the list lacks, or none.
	Name        Opt[string]
	USSType     Opt[string]  // USSType_Localised, or USSType: the kind of signal source
	ThreatLevel Opt[int]     // ThreatLevel
	SecondsLeft Opt[float64] // TimeRemaining: the seconds the signal source has left
	// SpawningState is SpawningState_Localised, or SpawningState.
	SpawningState Opt[string]
	// SpawningFaction is SpawningFaction_Localised, or SpawningFaction.
	SpawningFaction Opt[string]
	SpawningPower   Opt[string] // SpawningPower, as written
	OpposingPower   Opt[string] // OpposingPower, as written
}

// The two signal types of a carrier, whose names are another player's.
const (
	signalFleetCarrier    = "FleetCarrier"
	signalSquadronCarrier = "SquadronCarrier"
)

// AllSignalTypes returns the closed list of the signal types the server
// knows, the 18 words the game was seen to write as a signal's SignalType, in
// the order an answer shows them: the stations, the other places, the
// beacons, the sites, the signal sources, and last the two carrier types,
// FleetCarrier and SquadronCarrier. Each call returns a new slice.
//
// When the game writes a word the list lacks, adding it here is the whole
// fix: its name is then read, and the symbol check passes.
func AllSignalTypes() []string {
	return []string{
		"StationCoriolis", "StationONeilCylinder", "StationONeilOrbis", "StationBernalSphere",
		"StationDodec", "StationAsteroid", "StationMegaShip", "Outpost", "Megaship", "Installation",
		"NavBeacon", "TouristBeacon", "ResourceExtraction", "Combat", "Generic", "USS",
		signalFleetCarrier, signalSquadronCarrier,
	}
}

// SignalTypeListed says whether a word is one of AllSignalTypes, compared as
// written, case and all.
func SignalTypeListed(word string) bool {
	return slices.Contains(AllSignalTypes(), word)
}

// IsCarrierSignalType says whether a word is one of the two carrier types of
// AllSignalTypes, compared as written.
func IsCarrierSignalType(word string) bool {
	return word == signalFleetCarrier || word == signalSquadronCarrier
}

// SignalNameRead says whether the name of a signal of this type may be read:
// only when the type is on AllSignalTypes and is not a carrier's. It is the
// one rule that keeps a carrier's name, another player's, out of the server.
func SignalNameRead(signalType string) bool {
	return SignalTypeListed(signalType) && !IsCarrierSignalType(signalType)
}

// heldSignals is what a commander keeps of the signals: the system since the
// login, the list and the batch ahead.
type heldSignals struct {
	// placed says that a place line was applied since the commander's last
	// login; address and system are then its system's.
	placed  bool
	address SystemAddress
	system  string
	// since is the time the list counts from: the last login, or the place
	// line that made its system the list's when that came later.
	since time.Time
	list  signalSet
	ahead signalSet // the batch ahead
}

// signalSet is the rows of one system's signals: the list's or the batch
// ahead's.
type signalSet struct {
	// started says that the set is of address: the batch ahead holds a line.
	// The list's address is that of the system since the login.
	started bool
	address SystemAddress
	rows    []heldSignalRow
	notHeld int       // the lines not held because the set was full
	newest  time.Time // the time of the newest line held; zero when none is
}

// heldSignalRow is one row of a set: a signal source, or every line of one
// type and name.
type heldSignalRow struct {
	kind  string
	name  Opt[string]
	count int
	// second is the second of the last line counted, and inSecond how many
	// lines of that second were counted.
	second   time.Time
	inSecond int
	// first and last are the times of the row's first line and of its
	// newest.
	first, last time.Time
	// The parts of a signal source; a row of another type keeps none.
	ussType         Opt[string]
	threatLevel     Opt[int]
	expires         Opt[time.Time]
	spawningState   Opt[string]
	spawningFaction Opt[string]
	spawningPower   Opt[string]
	opposingPower   Opt[string]
}

// login empties the list and the batch ahead: the list counts from the
// login's time, and there is no system since the login.
func (h *heldSignals) login(at time.Time) {
	*h = heldSignals{since: at}
}

// place applies a place line: the first since the login, or one of another
// system, makes its system the list's, which takes the batch ahead when the
// batch is of that system; one of the same system keeps the list and takes
// the line's name. Every place line empties the batch ahead.
func (h *heldSignals) place(address SystemAddress, system string, at time.Time) {
	first := !h.placed
	if first || address != h.address {
		h.list = signalSet{}
		if h.ahead.started && h.ahead.address == address {
			h.list = h.ahead
		}
		if !first {
			h.since = at
		}
		h.placed, h.address = true, address
	}
	h.system = system
	h.ahead = signalSet{}
}

// line applies a signal line: into the list when it is of the system since
// the login, and otherwise into the batch ahead, which a line of another
// address starts anew. A line with no address or no type changes nothing.
func (h *heldSignals) line(e SignalDiscovered) {
	if !e.Address.Given || !e.Type.Given {
		return
	}
	address := e.Address.Value
	if h.placed && address == h.address {
		h.list.add(e)
		return
	}
	if !h.ahead.started || h.ahead.address != address {
		h.ahead = signalSet{started: true, address: address}
	}
	h.ahead.add(e)
}

// add holds a line in the set: a signal source as a row of its own, any other
// line counted into the row of its type and name. A line that would add a row
// to a full set is not held, and is counted.
func (s *signalSet) add(e SignalDiscovered) {
	i := -1
	if e.Type.Value != signalUSS {
		i = slices.IndexFunc(s.rows, func(r heldSignalRow) bool {
			return r.kind == e.Type.Value && r.name == e.Name
		})
	}
	if i < 0 {
		if len(s.rows) >= MaxSignalsHeld {
			s.notHeld++
			return
		}
		s.rows = append(s.rows, newSignalRow(e))
		i = len(s.rows) - 1
	}
	s.rows[i].counted(e.At)
	if e.At.After(s.newest) {
		s.newest = e.At
	}
}

// newSignalRow returns the row a line starts, with no line counted yet: of a
// signal source, every part the line gives and its expiry.
func newSignalRow(e SignalDiscovered) heldSignalRow {
	r := heldSignalRow{kind: e.Type.Value, name: e.Name, first: e.At, last: e.At}
	if e.Type.Value != signalUSS {
		return r
	}
	r.ussType, r.threatLevel = e.USSType, e.ThreatLevel
	r.spawningState, r.spawningFaction = e.SpawningState, e.SpawningFaction
	r.spawningPower, r.opposingPower = e.SpawningPower, e.OpposingPower
	r.expires = signalExpiry(e.At, e.SecondsLeft)
	return r
}

// signalExpiry returns when a signal source written at a time expires: the
// time plus its seconds left. There is none when the line gives no seconds
// left, or seconds below zero or above those of a hundred years, the bound a
// pledge's seconds have.
func signalExpiry(at time.Time, secondsLeft Opt[float64]) Opt[time.Time] {
	s := secondsLeft.Value
	if !secondsLeft.Given || !(s >= 0 && s <= float64(maxSecondsPledged)) {
		return Opt[time.Time]{}
	}
	return Some(at.Add(time.Duration(s * float64(time.Second))))
}

// counted counts a line of a time into the row: its count is the largest
// number of its lines whose time is one and the same second.
func (r *heldSignalRow) counted(at time.Time) {
	sec := at.Truncate(time.Second)
	if r.inSecond > 0 && sec.Equal(r.second) {
		r.inSecond++
	} else {
		r.second, r.inSecond = sec, 1
	}
	r.count = max(r.count, r.inSecond)
	if at.After(r.last) {
		r.last = at
	}
}

// SignalRow is one row of the signals, as a view shows it: a signal source,
// or the signals of one type and name. A part is given only when a line gave
// it.
type SignalRow struct {
	// Type is the game's word, as written; it may be a word AllSignalTypes
	// lacks.
	Type string
	// Name is the game's English text of the name, or the name as the game
	// wrote it. It is never given for a carrier's type, nor for a type
	// AllSignalTypes lacks.
	Name Opt[string]
	// Count is the largest number of the row's lines whose time is one and
	// the same second: how many signals of this type and name the game
	// listed at one time, never a sum over time. 1 for a signal source.
	Count int
	// FirstListed and LastListed are the times of the row's first and newest
	// line.
	FirstListed time.Time
	LastListed  time.Time
	// The parts of a signal source, a row of type USS; a row of another type
	// has none.
	USSType     Opt[string]
	ThreatLevel Opt[int]
	// Expires is when the signal source expires: its line's time plus the
	// seconds left the line gave. Expired says whether the clock the view
	// was taken at is past it; at the very second it is not.
	Expires         Opt[time.Time]
	Expired         bool
	SpawningState   Opt[string]
	SpawningFaction Opt[string]
	SpawningPower   Opt[string]
	OpposingPower   Opt[string]
}

// Signals is the signals the game listed for the system the player is in.
// Its values are set only when Known is KnownYes, which is once a place line
// is held since the commander's last login.
type Signals struct {
	Known Known
	// System is the name of the system the list is of.
	System string
	// Since is the time the list counts from: the last login, or the line
	// that placed the player in System when that came later.
	Since time.Time
	// NewestLine is the time of the newest signal line in the list; not given
	// when the list holds none.
	NewestLine Opt[time.Time]
	// Rows are every row of the list, at most MaxSignalsHeld: those that are
	// not of a signal source first, by type in the order of AllSignalTypes
	// and then by name, a type the list lacks after the others, by its word;
	// then the signal sources that are not expired, the soonest expiry first
	// and one with no expiry after them; then the expired ones, the latest
	// expiry first.
	Rows []SignalRow
	// LinesNotHeld is how many lines were not held because the list was
	// full, or the batch ahead it came from.
	LinesNotHeld int
}

// Signals returns the signals of the system the current commander is in, as
// they stand at now, the clock a signal source's expiry is judged by. With no
// commander they are not known for the reason every part gives then; with no
// place line since the commander's last login, they are not written yet. A
// replay reads it one event at a time.
func (s *State) Signals(now time.Time) Signals {
	c := s.current
	if c == nil {
		return Signals{Known: s.reason(c, false)}
	}
	h := c.signals
	if !h.placed {
		return Signals{Known: NotWrittenYet}
	}
	out := Signals{Known: KnownYes, System: h.system, Since: h.since, LinesNotHeld: h.list.notHeld}
	if !h.list.newest.IsZero() {
		out.NewestLine = Some(h.list.newest)
	}
	out.Rows = make([]SignalRow, 0, len(h.list.rows))
	for _, r := range h.list.rows {
		out.Rows = append(out.Rows, r.view(now))
	}
	order := signalTypeOrder()
	slices.SortStableFunc(out.Rows, func(a, b SignalRow) int { return compareSignalRows(order, a, b) })
	return out
}

// view returns a held row as a view shows it, at now.
func (r heldSignalRow) view(now time.Time) SignalRow {
	return SignalRow{
		Type: r.kind, Name: r.name, Count: r.count, FirstListed: r.first, LastListed: r.last,
		USSType: r.ussType, ThreatLevel: r.threatLevel,
		Expires: r.expires, Expired: r.expires.Given && now.After(r.expires.Value),
		SpawningState: r.spawningState, SpawningFaction: r.spawningFaction,
		SpawningPower: r.spawningPower, OpposingPower: r.opposingPower,
	}
}

// signalTypeOrder returns the place of each word of AllSignalTypes in it.
func signalTypeOrder() map[string]int {
	order := map[string]int{}
	for i, w := range AllSignalTypes() {
		order[w] = i
	}
	return order
}

// compareSignalRows orders the rows of the signals as Signals.Rows says.
func compareSignalRows(order map[string]int, a, b SignalRow) int {
	if ga, gb := signalRowGroup(a), signalRowGroup(b); ga != gb {
		return cmp.Compare(ga, gb)
	}
	switch signalRowGroup(a) {
	case 0:
		ia, aListed := order[a.Type]
		ib, bListed := order[b.Type]
		switch {
		case aListed && bListed && ia != ib:
			return cmp.Compare(ia, ib)
		case aListed != bListed:
			if aListed {
				return -1
			}
			return 1
		}
		return cmp.Or(strings.Compare(a.Type, b.Type), strings.Compare(a.Name.Value, b.Name.Value))
	case 1:
		switch {
		case a.Expires.Given && b.Expires.Given:
			return a.Expires.Value.Compare(b.Expires.Value)
		case a.Expires.Given:
			return -1
		case b.Expires.Given:
			return 1
		}
		return 0
	}
	return b.Expires.Value.Compare(a.Expires.Value)
}

// signalRowGroup is the group a row is ordered in: 0 for a row that is not of
// a signal source, 1 for a signal source not expired, 2 for one expired.
func signalRowGroup(r SignalRow) int {
	switch {
	case r.Type != signalUSS:
		return 0
	case r.Expired:
		return 2
	}
	return 1
}

// SignalWarnings returns the warnings of the rows of the signals an answer
// shows: one WarnSignalTypeNotListed with the number of rows whose type
// AllSignalTypes lacks, when there are any. It holds no word.
func SignalWarnings(shown []SignalRow) []Warning {
	n := 0
	for _, r := range shown {
		if !SignalTypeListed(r.Type) {
			n++
		}
	}
	if n == 0 {
		return nil
	}
	return []Warning{{Kind: WarnSignalTypeNotListed, Count: n}}
}
