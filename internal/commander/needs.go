package commander

import (
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// LookBack is how far back the walk reaches: a file whose name time is more
// than LookBack before the newest file's name time ends the walk and is not
// used. It is the one cap on the walk.
const LookBack = 180 * 24 * time.Hour

// Need is one thing a question needs found before its answer can be given:
// a name, and a pure function that says, from the batches held, oldest
// first, whether it has been found. While a need of a question is not met
// the Tracker walks back one file.
//
// Later cycles add needs, each with its own test. They do not change the
// walk. A question that shows the ship, its loadout or the place uses those
// needs beside its own: after a login on foot or in the SRV they are found
// only by the walk back.
type Need struct {
	Name  string
	Found func(held []Batch) bool
}

// The needs of this cycle.
var (
	// needLogin is met when a Login is held. A file that is a continued
	// part and holds none is never the stopping point: the commander of its
	// events is in the part before, so the walk goes on to it.
	needLogin = Need{Name: "a login", Found: func(held []Batch) bool {
		if !holdsLogin(held, nil) {
			return false
		}
		oldest := held[0].File
		if oldest.Part > 1 {
			return holdsLogin(held, &oldest)
		}
		return true
	}}

	// needPlace is met when an event that places the player in a system is
	// held for the current commander.
	needPlace = Need{Name: "a place", Found: func(held []Batch) bool {
		return anyOfCurrent(held, func(e Event) bool {
			switch e.(type) {
			case Located, Jumped, CarrierJumped:
				return true
			}
			return false
		})
	}}

	// needShip is met when an event that names a ship, not a suit, an SRV, a
	// taxi or a fighter, is held for the current commander.
	needShip = Need{Name: "the ship", Found: func(held []Batch) bool {
		return anyOfCurrent(held, func(e Event) bool {
			switch e := e.(type) {
			case ShipSeen, ShipSwitched:
				return true
			case GameLoaded:
				return e.Vessel.Given && gamedata.VesselKindOf(e.Vessel.Value) == gamedata.VesselShip
			}
			return false
		})
	}}
)

// The needs of each question.
var (
	placeNeeds  = []Need{needLogin, needPlace}
	statusNeeds = []Need{needLogin, needPlace, needShip}
)

// allFound says whether every need is met.
func allFound(needs []Need, held []Batch) bool {
	for _, n := range needs {
		if !n.Found(held) {
			return false
		}
	}
	return true
}

// holdsLogin says whether a Login is held outside a Legacy file: in any
// file when only is nil, and otherwise in that file.
func holdsLogin(held []Batch, only *FileRef) bool {
	for _, b := range held {
		if isLegacy(b.Header) || only != nil && keyOf(b.File) != keyOf(*only) {
			continue
		}
		for _, e := range b.Events {
			if _, ok := e.(Login); ok {
				return true
			}
		}
	}
	return false
}

// anyOfCurrent says whether match holds for any event of the current
// commander among the batches held: the events after a Login of the
// commander of the latest Login, up to the next Login of another. It
// attributes events as State does: Legacy files are skipped, and an event
// before any Login belongs to no one.
func anyOfCurrent(held []Batch, match func(Event) bool) bool {
	var current account
	found := false
	for _, b := range held {
		if isLegacy(b.Header) {
			continue
		}
		for _, e := range b.Events {
			if l, ok := e.(Login); ok {
				current, found = accountOf(l), true
			}
		}
	}
	if !found {
		return false
	}
	var owner account
	owned := false
	for _, b := range held {
		if isLegacy(b.Header) {
			continue
		}
		for _, e := range b.Events {
			if l, ok := e.(Login); ok {
				owner, owned = accountOf(l), true
				continue
			}
			if owned && owner == current && match(e) {
				return true
			}
		}
	}
	return false
}
