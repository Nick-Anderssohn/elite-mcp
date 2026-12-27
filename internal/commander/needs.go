package commander

import (
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// LookBack is how far back the walk reaches: a file whose name time is more
// than LookBack before the newest file's name time ends the walk and is not
// used. It is the one cap on the walk.
const LookBack = 180 * 24 * time.Hour

// Need is one thing a question needs found before its answer can be given:
// a name, and a pure function that says whether it has been found. It is
// given the State built from the batches held, so which events belong to
// the current commander is decided by State alone, and the batches
// themselves, oldest first. While a need of a question is not met the
// Tracker walks back one file.
//
// Later cycles add needs, each with its own test. They do not change the
// walk. A question that shows the ship, its loadout or the place uses those
// needs beside its own: after a login on foot or in the SRV they are found
// only by the walk back.
type Need struct {
	Name  string
	Found func(s *State, held []Batch) bool
}

// The needs of the questions.
var (
	// needLogin is met when a Login is held. A file that is a continued
	// part and holds none is never the stopping point: the commander of its
	// events is in the part before, so the walk goes on to it.
	needLogin = Need{Name: "a login", Found: func(s *State, held []Batch) bool {
		if _, ok := s.Commander(); !ok {
			return false
		}
		oldest := held[0].File
		return oldest.Part <= 1 || holdsLogin(held, oldest)
	}}

	// needPlace is met when the current commander's place is known: an
	// event that places the player in a system is held for them.
	needPlace = Need{Name: "a place", Found: func(s *State, _ []Batch) bool {
		return s.Place().Known == KnownYes
	}}

	// needShip is met when the current commander's ship is known: an event
	// that names a ship, not a suit, an SRV, a taxi or a fighter, is held
	// for them.
	needShip = Need{Name: "the ship", Found: func(s *State, _ []Batch) bool {
		return s.Ship().Known == KnownYes
	}}

	// needLoadout is met when a loadout line of the current ship is held for
	// the current commander: a ShipSeen of the current ship's id.
	needLoadout = Need{Name: "the loadout of the current ship", Found: func(s *State, _ []Batch) bool {
		return s.currentHeld() != nil
	}}

	// needMissionList is met when a login's mission list is held for the
	// current commander.
	needMissionList = Need{Name: "the mission list", Found: func(s *State, _ []Batch) bool {
		return s.missionsListed()
	}}

	// needAcceptances is met when every mission the current commander's last
	// list named as active or complete, and that is still held, has its
	// acceptance held: a mission's details are written only when it is
	// accepted, which can be in an older file. A mission the list named as
	// failed is not looked for. When the walk ends with this need unmet, each
	// mission still lacking its acceptance is a stub.
	needAcceptances = Need{Name: "the acceptance of each listed mission", Found: func(s *State, _ []Batch) bool {
		return s.acceptancesHeld()
	}}

	// needVouchersSinceDeath is met when a death of the current commander is
	// held: a death clears every voucher, so the ledger needs nothing older.
	// With no death in reach it is never met, and the walk goes on to the
	// look-back cap or the oldest file, so that the ledger counts from the
	// same point whatever was asked before.
	needVouchersSinceDeath = Need{Name: "the vouchers since the last death", Found: func(s *State, _ []Batch) bool {
		return s.diedHeld()
	}}

	// needStoredModuleList is met when a list of stored modules is held for
	// the current commander. The game writes one only when the player opens
	// outfitting, never at a login.
	needStoredModuleList = Need{Name: "the last list of stored modules", Found: func(s *State, _ []Batch) bool {
		return s.storedModulesListed()
	}}

	// needStoredShipList is met when a list of stored ships is held for the
	// current commander. The game writes one only when the player opens a
	// shipyard, never at a login.
	needStoredShipList = Need{Name: "the last list of stored ships", Found: func(s *State, _ []Batch) bool {
		return s.storedShipsListed()
	}}

	// needStatistics is met when a statistics line is held for the current
	// commander. The game writes one at every login, but up to about a minute
	// into it, so a login that is still arriving, or was cut off, may have
	// none: the walk then goes on to an earlier login's, and the answer is the
	// same whatever was asked before.
	needStatistics = Need{Name: "the last statistics", Found: func(s *State, _ []Batch) bool {
		return s.statisticsListed()
	}}

	// needWholeLookBack is never met, so the walk goes on to the look-back
	// cap or the oldest file. A stored answer is the game's last list patched
	// by every line since, and much of it comes from lines older than the
	// list: the name of a station, the destination of a thing in transit,
	// whether a ship was redeemed, and a stored ship's name and ident. Read
	// whole, the look-back gives each of them whenever a file inside it holds
	// the line, and the answer does not depend on what was asked before.
	needWholeLookBack = Need{Name: "every journal file inside the look-back", Found: func(*State, []Batch) bool {
		return false
	}}
)

// needHold is met when no older file can change what the state says of the
// hold of the ship flown: a cargo line listed it since the ship was first
// shown, or a switch to the ship is held, which dropped the hold of the ship
// left. The game lists the hold at every load in a ship, so the walk goes on
// for it only when the newest login has not written its list. With no such line
// in reach it is never met, and the walk goes on to the look-back cap or the
// oldest file, so the answer is the same whatever was asked before.
var needHold = Need{Name: "the hold of the ship flown", Found: func(s *State, _ []Batch) bool {
	c := s.current
	return c != nil && c.ship.known &&
		(len(c.flown) > 1 || c.cargo.listed && !c.cargo.listAt.Before(c.shipSince()))
}}

// needStationMarket is met when the current commander is at no station, or
// is at one whose market id a line gave. A line of the same station that
// gives no market id, as an on-foot login in a station does, keeps the one
// held, so it may be in an older file; with no such line in reach it is never
// met, and the walk goes on to the look-back cap or the oldest file, so the
// answer is the same whatever was asked before.
var needStationMarket = Need{Name: "the market of the station the player is at", Found: func(s *State, _ []Batch) bool {
	c := s.current
	return c != nil && (!c.atStation() || c.market.Given)
}}

// needShipAtPowerFile returns the need of the ship at the time a power file
// was written: it is met when the journals held show the current
// commander's ship at or before that time, so that every module line and
// switch of ship since is held and the draw can be judged by them. It is
// also met as soon as the journals held show that the file is another
// commander's: the file is then not used, and a deeper walk cannot change
// that. Its name does not hold the time.
func needShipAtPowerFile(at time.Time) Need {
	return Need{Name: "the ship at the power file's time", Found: func(s *State, _ []Batch) bool {
		return s.shipHeldAt(at) || (s.current != nil && s.ofAnotherCommander(at))
	}}
}

// needPledge is met when the last line held that says anything of the current
// commander's pledge says they left, or when the pledge held gives its Power,
// its rank, its merits and its start. With no such line in reach it is never
// met, so the walk goes on to the look-back cap or the oldest file, and the
// answer "not pledged" comes from the same reading whatever was asked before.
var needPledge = Need{Name: "the pledge and its figures", Found: func(s *State, _ []Batch) bool {
	return s.pledgeComplete()
}}

// needPledgedPower is met when the last line held that says anything of the
// current commander's pledge says they left, or when the pledge held gives
// its Power. With no such line in reach it is never met, as needPledge.
var needPledgedPower = Need{Name: "the pledged Power", Found: func(s *State, _ []Batch) bool {
	return s.pledgedPowerSettled()
}}

// needSinceCycleStart returns the need of the journal files since the
// Powerplay cycle that holds now began: it is met when the oldest file held
// has a known start at or before the cycle's start. A start that is not known
// does not meet it. Its name does not hold the time.
func needSinceCycleStart(now time.Time) Need {
	start := gamedata.PowerplayCycleStart(now)
	return Need{Name: "the journal files since the cycle began", Found: func(_ *State, held []Batch) bool {
		if len(held) == 0 {
			return false
		}
		h := held[0].Header
		return h.Known && !h.Started.IsZero() && !h.Started.After(start)
	}}
}

// pledgeCallNeeds returns what the clock adds to the needs of the pledge
// question: the journal files since the cycle that holds now began.
func pledgeCallNeeds(now time.Time) []Need {
	return []Need{needSinceCycleStart(now)}
}

// powerFileNeeds returns what a power file read adds to the needs of the
// question that read it: the ship at its time for a file present, and
// nothing for a file absent, not ready or unusable, which no walk can judge.
func powerFileNeeds(f SideFile[ModulePower]) []Need {
	if f.State != SidePresent {
		return nil
	}
	return []Need{needShipAtPowerFile(f.At)}
}

// The needs of each question.
var (
	placeNeeds  = []Need{needLogin, needPlace}
	statusNeeds = []Need{needLogin, needPlace, needShip}
	// loadoutNeeds are the ship and its loadout. The question also reads
	// ModulesInfo.json, which adds, for that call, the ship at the file's
	// time (powerFileNeeds).
	loadoutNeeds = []Need{needLogin, needShip, needLoadout}
	routeNeeds   = []Need{needLogin, needPlace}
	// materialsNeeds is a login alone: the game writes the full list of
	// materials at every login.
	materialsNeeds = []Need{needLogin}
	// engineersNeeds is a login alone: the game writes the list of the
	// player's progress with the engineers at every login.
	engineersNeeds = []Need{needLogin}
	// ranksNeeds is a login alone: the game writes the ranks and their
	// progress at every login.
	ranksNeeds = []Need{needLogin}
	// missionsNeeds are the login's mission list and the acceptance of each
	// mission it names as open.
	missionsNeeds = []Need{needLogin, needMissionList, needAcceptances}
	// vouchersNeeds are the vouchers since the last death: the game writes no
	// list of them, so the ledger is built from every award and redemption
	// since.
	vouchersNeeds = []Need{needLogin, needVouchersSinceDeath}
	// finesAndBountiesNeeds are a login and every journal file inside the
	// look-back: the game writes no list of the fines and bounties, and a
	// payment clears what crime lines of any age gave, so the estimate is
	// built from every crime and payment line inside it, and the answer does
	// not depend on what was asked before.
	finesAndBountiesNeeds = []Need{needLogin, needWholeLookBack}
	// tradesNeeds are a login and every journal file inside the look-back:
	// the game writes no list of the trades, so the ledger is built from every
	// trade line inside it, and the answer does not depend on what was asked
	// before.
	tradesNeeds = []Need{needLogin, needWholeLookBack}
	// exobiologyNeeds are a login and every journal file inside the
	// look-back: the game writes no list of the runs, the genera of a body or
	// the sales, so the ledger is built from every exobiology line inside it,
	// and the answer does not depend on what was asked before.
	exobiologyNeeds = []Need{needLogin, needWholeLookBack}
	// statisticsNeeds are a login and the game's last statistics line, which
	// is in an older file when the newest login has not written its own.
	statisticsNeeds = []Need{needLogin, needStatistics}
	// factionReputationNeeds are a login and every journal file inside the
	// look-back: a faction's last figure is in the last place line of a system
	// it is in, which can be of any age, so the record is built from every
	// place line inside it, and the answer does not depend on what was asked
	// before.
	factionReputationNeeds = []Need{needLogin, needWholeLookBack}
	// marketNeeds are those of the place, against which the player's station
	// is judged, and the market id of the station the player is at, when
	// they are at one.
	marketNeeds = []Need{needLogin, needPlace, needStationMarket}
	// cargoNeeds holds the loadout of the current ship: the hold's size is
	// on the loadout line, which after a login on foot is in an older file.
	cargoNeeds = []Need{needLogin, needShip, needLoadout}
	// jumpShipNeeds are those of the loadout, without the power file's, and
	// the hold: a cargo line of an older file, which another question may have
	// read, can say what it holds when no line of the newest does.
	jumpShipNeeds = joinNeeds(loadoutNeeds, []Need{needHold})
	// storedModulesNeeds are a login, the last list of stored modules, which
	// the walk back looks for in older files, and every journal file inside
	// the look-back, for what older lines give the list.
	storedModulesNeeds = []Need{needLogin, needStoredModuleList, needWholeLookBack}
	// storedShipsNeeds are a login, the last list of stored ships, which the
	// walk back looks for in older files, the ship flown, which the answer
	// shows beside the list: after a login on foot it is in an older file,
	// and every journal file inside the look-back, for what older lines give
	// the list.
	storedShipsNeeds = []Need{needLogin, needStoredShipList, needShip, needWholeLookBack}
	// pledgeNeeds are a login and the pledge with its figures; the question
	// adds, for each call, the journal files since the cycle began
	// (pledgeCallNeeds).
	pledgeNeeds = []Need{needLogin, needPledge}
	// politicsNeeds are a login, the place, whose line gives the politics,
	// and the pledged Power, which the answer compares with the system's.
	politicsNeeds = []Need{needLogin, needPlace, needPledgedPower}
	// signalsNeeds is a login alone: the signals shown are those the game
	// wrote since the commander's last login, which every reading holds. The
	// place is not a need: a place from before the login is not the
	// signals' system.
	signalsNeeds = []Need{needLogin}
	// engineeringInputsNeeds are the needs of the three questions it joins,
	// each once, and no other.
	engineeringInputsNeeds = joinNeeds(loadoutNeeds, materialsNeeds, engineersNeeds)
	// loadoutOfShipNeeds and engineeringInputsOfShipNeeds, the needs of the
	// questions that name a ship by its id, are those of the question each
	// extends joined with those of the stored ships, which hold the whole
	// look-back: whether an id is the player's is decided by the stored ships
	// held, and a stored ship's loadout line, its name and its ident can lie
	// anywhere inside the look-back, so the answer is of every journal file
	// inside it, whatever was asked before.
	// JumpShip given an id has the first.
	loadoutOfShipNeeds           = joinNeeds(loadoutNeeds, storedShipsNeeds)
	engineeringInputsOfShipNeeds = joinNeeds(engineeringInputsNeeds, storedShipsNeeds)
)

// joinNeeds returns every need of the lists, each once by its name, in the
// order first given.
func joinNeeds(lists ...[]Need) []Need {
	var out []Need
	for _, l := range lists {
		for _, n := range l {
			if !slices.ContainsFunc(out, func(m Need) bool { return m.Name == n.Name }) {
				out = append(out, n)
			}
		}
	}
	return out
}

// allFound says whether every need is met by s, the State built from the
// batches held.
func allFound(needs []Need, s *State, held []Batch) bool {
	for _, n := range needs {
		if !n.Found(s, held) {
			return false
		}
	}
	return true
}

// holdsLogin says whether the file f holds a Login, outside a Legacy file.
func holdsLogin(held []Batch, f FileRef) bool {
	for _, b := range held {
		if keyOf(b.File) != keyOf(f) || isLegacy(b.Header) {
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

// replay returns the State the batches build, applied oldest first.
func replay(held []Batch) *State {
	s := NewState()
	for _, b := range held {
		s.ApplyBatch(b)
	}
	return s
}
