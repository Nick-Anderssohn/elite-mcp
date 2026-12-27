package commander

import (
	"strconv"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// State is the player's state that events are applied to: the one
// implementation of the rules that build it.
//
// The Tracker applies events through it, and so can a test or a live check
// that replays journal files one line at a time: make one with NewState,
// apply batches or single events to it in order, oldest first, and read its
// parts. There is no second implementation of any rule.
//
// To apply a file one event at a time, apply its batch with no events first
// (that sets the facts of the file: which it is, whether it is skipped,
// what it counted), then each event with Apply.
//
// The rules, each a row of docs/plan-milestone-2.md (in git at 2ee39ee), section 5.4:
//
//   - Each event replaces only its own part of the state. Nothing is reset
//     at a login, so a login still arriving serves the earlier values of the
//     parts that have not come yet. A partial block after a death is the
//     same. The one exception is the signals of the system, which a login
//     empties: the place held from before a login is not their system.
//   - A login arrives from its Login until the LoginListsArrived of the
//     same block. A GameClosed ends it, and so does the start of a file
//     that is not a continued part, a Legacy file included: a login block
//     never spans two files, so one cut off by a crash ends there.
//   - State is kept by account id, and an event belongs to the commander of
//     the latest Login before it, across files. Only the current
//     commander's state is read: the commander of the latest Login. The
//     account id never leaves this package.
//   - A file whose header gives a game version below 4.0.0 is the Legacy
//     galaxy and is skipped whole.
//   - The game's state comes from the newest file alone.
//   - Docked, landed and on foot come from journal events alone; the rules
//     are those of the place methods below.
//   - A login in a suit, an SRV, a taxi or a fighter does not change the
//     ship; a ship's type is shown by the latest display name the journal
//     gave for its code.
//   - A loadout is kept under its ship's id and patched by the module lines
//     between two loadout lines; the rules are those of loadout.go.
//   - The materials are the game's last list, with every change since
//     applied and clamped after each event, and whether a Powerplay line and
//     a change of the Powerplay rank came since the list; the rules are
//     those of materials.go.
//   - The ship's cargo is the cargo file or the last cargo line that listed
//     the ship's hold, never the SRV's; the rules are those of cargo.go.
//   - The progress with the engineers is the game's last list, with every
//     single line since merged into it; the rules are those of engineers.go.
//   - The pilot ranks are the game's last lists, with every promotion since
//     applied; the rules are those of ranks.go.
//   - The missions are the game's last list, with every acceptance, end,
//     redirect and cargo depot line since applied; a mission's details and
//     its origin come from its acceptance. The rules are those of
//     missions.go.
//   - The unclaimed vouchers are a ledger by kind and faction: awards add,
//     redemptions take what they name, a death clears; it counts from the
//     last death or the oldest file applied. The rules are those of
//     vouchers.go.
//   - The fines and bounties on the player are an estimate by kind, faction
//     and system from the crime lines of the old form, less what the payment
//     lines cleared, beside the records of the lines of the new form, which
//     are never added up; a death clears nothing. The rules are those of
//     crimes.go.
//   - The stored modules are the game's last list, with every store,
//     retrieval, purchase, sale and fetch since applied; the rules are those
//     of stored_modules.go. A line that also patches the loadout changes
//     storage first, so that a stored module takes the engineering its slot
//     held.
//   - The stored ships are the game's last list, with every swap, purchase,
//     sale, transfer and redemption since applied; the rules are those of
//     stored_ships.go. A swap changes storage before the ship flown changes,
//     so that the ship flown before is the one stored.
//   - The name of every station a line names with its market id is kept, by
//     that id, and the display text a line gives a station's name, by that
//     name; the rules are those of storage.go.
//   - The trades are the commander's market purchases and sales, each with
//     the station held when its line was applied, when that station's market
//     is the line's, the government kept for that market then, and the
//     system and the security of the last place line; the governments are
//     kept by market id and the commodity names by code. The rules are those
//     of trades.go.
//   - The Powerplay pledge is what the last line about it says, with the
//     gains of merits of the pledge held; a login says nothing of it. The
//     rules are those of pledge.go.
//   - The politics of the system are those of the last place line, whole;
//     the rules are those of politics.go.
//   - The reputation with the superpowers is the game's last list; the
//     rules are those of reputation.go.
//   - The signals of the system are the lines the game wrote since the last
//     login for the system the last place line since it names, a signal
//     line's own address saying whose it is, with the batch the game wrote
//     ahead of the place line; a login empties them. The rules are those of
//     signals.go.
//   - The exobiology ledger is the commander's runs of species on bodies, the
//     genera of the last genus list given for each body, and the sales
//     matched to the runs, a death clearing the unsold and unfinished runs;
//     the names of bodies and systems are kept as game facts, by system
//     address and body id and by system address. The rules are those of
//     exobiology.go.
//   - The career statistics are the game's last line of them, whole; the
//     rules are those of statistics.go.
//   - The reputation with each minor faction is the figure of the last place
//     line that gave one, whichever system it names, with that system and the
//     line's time; a line that gives none changes nothing. The rules are those
//     of factionreputation.go.
//
// A State is not safe for concurrent use.
type State struct {
	commanders map[account]*commanderState
	current    *commanderState // the commander of the latest Login; nil before one
	currentKey account
	logins     []loginMark // every Login applied, in order

	// typeNames is the latest display name the journal gave for each ship
	// type, by its code in normal form. It is a game fact, not a
	// commander's.
	typeNames map[string]string
	// stations is the name the journal gave each station, by its market id.
	// It is a game fact, not a commander's.
	stations map[MarketID]string
	// stationTexts is the display text the journal last gave each station's
	// name, by that name in lower case. It is a game fact, not a commander's,
	// and changes what a view shows of a station's name, and nothing else.
	stationTexts map[string]string
	// governments is the government the journal last gave each station, by
	// its market id. It is a game fact, not a commander's.
	governments map[MarketID]string
	// commodityNames is the display name the journal last gave each
	// commodity on a trade line, by its code in normal form. It is a game
	// fact, not a commander's.
	commodityNames map[string]string
	// bodyNames is the name the journal last gave each body, by its system's
	// address and its body id, and systemNames the name it last gave each
	// system, by its address. Each is a game fact, not a commander's; the
	// rules are those of exobiology.go.
	bodyNames   map[bodyKey]string
	systemNames map[SystemAddress]string

	file       fileFacts            // the file of the latest batch applied
	skipping   bool                 // the latest batch is of a Legacy file
	asOf       time.Time            // the newest line applied
	dropped    int                  // lines of the files applied that could not be decoded
	unreadable map[fileKey]struct{} // files whose latest batch could not be read
	// oldestStart is the start of the oldest file applied: the time of the
	// first line of the first batch applied whose header was read. The
	// vouchers count from it when no death is held.
	oldestStart time.Time
	// version is the game version of the file of the latest batch applied, as
	// its header gives it; not given when that header is not known.
	version Opt[string]

	// missing is the reason given for a part that was not found, outside
	// a login that is still arriving.
	missing Known
	// walkGoesOn says that older files are left to read: the walk back
	// stopped because the needs of the questions asked were met. A part no
	// need looks for is then not looked for, rather than missing. False for
	// a State built alone, which has every file it is given.
	walkGoesOn bool
}

// account identifies a commander: by the account id when the line gives
// one, and otherwise by the commander's name.
type account struct {
	id     string
	byName bool
}

// accountOf returns the account of a Login.
func accountOf(l Login) account {
	if l.AccountID.Given && l.AccountID.Value != "" {
		return account{id: l.AccountID.Value}
	}
	return account{id: l.Name, byName: true}
}

// loginMark is when a commander logged in.
type loginMark struct {
	at  time.Time
	who account
}

// fileKey identifies a journal file.
type fileKey struct {
	nameTime int64 // NameTime in Unix nanoseconds
	part     int
}

func keyOf(f FileRef) fileKey { return fileKey{nameTime: f.NameTime.UnixNano(), part: f.Part} }

// fileFacts are what the newest file applied says about the game's state.
type fileFacts struct {
	started  bool // a batch has been applied
	key      fileKey
	part     int
	hasLogin bool // the file holds a Login
	closed   bool // the latest event of the file is a GameClosed
}

// commanderState is one commander's part of the state.
type commanderState struct {
	name     string
	arriving bool // a Login has been applied and its LoginListsArrived has not
	loaded   bool // a GameLoaded has been applied since the latest Login

	hasPlace bool
	place    Place // Known is not used here
	station  string
	stType   string
	market   Opt[MarketID] // the market of station, when a line gave it

	ship  shipState
	names map[ShipID]shipNames // the latest name and ident the journal gave for each ship

	credits Credits // KnownYes once a GameLoaded has been applied

	// loadouts is the loadout held for each ship: the game's last loadout
	// line for it, patched since.
	loadouts map[ShipID]*heldLoadout
	// outfitChangedAt is the latest time a module of the ship flown changed
	// (a module line), or the ship flown changed: a power draw written
	// before it is stale. Zero when neither happened.
	outfitChangedAt time.Time
	// flown is the history of the ship flown, oldest first: one entry for
	// the first ship the journals held show, and one for each change to
	// another ship after it. It is the one record of which ship was flown
	// when: firstShipAt and shipSince read it. Empty while no ship is known.
	flown []flownShip

	// materials are the game's last list of the commander's materials, with
	// every change since; the rules are those of materials.go.
	materials heldMaterials

	// cargo is what the cargo lines said of the hold of the ship flown; the
	// rules are those of cargo.go.
	cargo heldCargo

	// engineers is the game's last list of the commander's progress with the
	// engineers, with every single line merged since; the rules are those of
	// engineers.go.
	engineers heldEngineers

	// ranks are the game's last lists of the commander's pilot ranks and
	// their progress, with every promotion since; the rules are those of
	// ranks.go.
	ranks heldRanks

	// missions are the game's last list of the commander's missions, with
	// every line since; the rules are those of missions.go.
	missions heldMissions

	// vouchers is the ledger of the commander's unclaimed vouchers since
	// their last death; the rules are those of vouchers.go.
	vouchers heldVouchers

	// crimes are the fines and bounties on the commander and the records of
	// the crime lines; the rules are those of crimes.go.
	crimes heldCrimes

	// trades are the commander's market purchases and sales, in the order
	// applied; the rules are those of trades.go.
	trades []heldTrade

	// storedModules are the game's last list of the commander's stored
	// modules, with every line since; the rules are those of
	// stored_modules.go.
	storedModules heldStoredModules
	// awaitingFirstLoadout holds the ships a ShipRedeemed line named whose
	// first loadout line has not come yet.
	awaitingFirstLoadout map[ShipID]bool
	// cameWith holds, for each redeemed ship, the slots (in normal form)
	// that still hold the module they had in its first loadout line.
	cameWith map[ShipID]map[string]bool

	// storedShips are the game's last list of the commander's stored ships,
	// with every line since; the rules are those of stored_ships.go.
	storedShips heldStoredShips

	// pledge is what the lines held say of the commander's Powerplay pledge;
	// the rules are those of pledge.go.
	pledge heldPledge
	// politics are the politics of the last place line applied; the rules
	// are those of politics.go.
	politics heldPolitics
	// reputation is the game's last list of the commander's reputation with
	// the superpowers; the rules are those of reputation.go.
	reputation heldReputation
	// signals are the signals of the system since the last login, and the
	// batch the game wrote ahead of a place line; the rules are those of
	// signals.go.
	signals heldSignals
	// exobiology is the commander's exobiology ledger: the runs of species on
	// bodies, the genera of each body and the sales; the rules are those of
	// exobiology.go.
	exobiology heldExobiology
	// statistics are the game's last lifetime statistics of the commander;
	// the rules are those of statistics.go.
	statistics heldStatistics
	// factions are the last figure the place lines gave for the commander's
	// reputation with each minor faction; the rules are those of
	// factionreputation.go.
	factions heldFactions
}

// shipState is the ship flown.
type shipState struct {
	known   bool
	code    string // in normal form
	written string // as the journal wrote it
	id      Opt[ShipID]
	name    Opt[string]
	ident   Opt[string]
	// switched is true when the player switched to this ship in a shipyard
	// and no line has named it since: its loadout is then not written yet.
	switched bool
}

// flownShip is one entry of the history of the ship flown: the ship that
// became the one flown at a time, by its type and id.
type flownShip struct {
	at   time.Time
	code string // in normal form
	id   Opt[ShipID]
}

// is says whether the entry's ship is the ship of a type and id: two ships
// are the same when they have the same id and the same type, as fly takes
// them.
func (f flownShip) is(code string, id Opt[ShipID]) bool {
	return f.id == id && f.code == code
}

// firstShipAt is when the first ship the journals held show was flown. What
// changed before it is not in them. Zero while no ship is known.
func (c *commanderState) firstShipAt() time.Time {
	if len(c.flown) == 0 {
		return time.Time{}
	}
	return c.flown[0].at
}

// shipSince is when the ship flown became the one flown: the first ship the
// journals held show, or the latest change to another. A cargo file written
// before it lists another ship's hold. Zero while no ship is known.
func (c *commanderState) shipSince() time.Time {
	if len(c.flown) == 0 {
		return time.Time{}
	}
	return c.flown[len(c.flown)-1].at
}

// shipAt returns the ship flown at a time: that of the last entry of the
// history at or before it. There is none, and ok is false, when the first
// entry is after the time, or no ship is known: the journals held do not
// show which ship was flown then. A time that is the time of a change is
// the ship changed to's.
func (c *commanderState) shipAt(at time.Time) (ship flownShip, ok bool) {
	for i := len(c.flown) - 1; i >= 0; i-- {
		if !c.flown[i].at.After(at) {
			return c.flown[i], true
		}
	}
	return flownShip{}, false
}

// shipNames is what the journal named one ship. A name given and empty means
// the ship has none; a name not given means the journals read have not said.
// An ident is never given and empty.
type shipNames struct {
	name  Opt[string]
	ident Opt[string]
}

// with returns the names after a line that gives a ship's name and ident: the
// one rule for what they mean, which every line that names a ship goes
// through. The game writes a ship with no name as an empty name or a name of
// one space, and a login with no ident of the player's own as an empty ident.
//
//   - A name with a character that is not a space is the ship's name, as
//     written.
//   - A name that is empty or only spaces means the ship has no name: it is
//     held as given and empty.
//   - An ident with a character that is not a space is the ship's ident, as
//     written.
//   - A name or an ident not given, and an ident that is empty or only
//     spaces, change nothing: what was held stays.
func (n shipNames) with(name, ident Opt[string]) shipNames {
	if name.Given {
		n.name = name
		if blank(name.Value) {
			n.name = Some("")
		}
	}
	if ident.Given && !blank(ident.Value) {
		n.ident = ident
	}
	return n
}

// blank says whether a text holds no character that is not a space.
func blank(s string) bool { return strings.TrimSpace(s) == "" }

// NewState returns an empty state: no commander, no file.
func NewState() *State {
	return &State{
		commanders:     map[account]*commanderState{},
		typeNames:      map[string]string{},
		stations:       map[MarketID]string{},
		stationTexts:   map[string]string{},
		governments:    map[MarketID]string{},
		commodityNames: map[string]string{},
		bodyNames:      map[bodyKey]string{},
		systemNames:    map[SystemAddress]string{},
		unreadable:     map[fileKey]struct{}{},
		missing:        NotInJournals,
	}
}

// ApplyBatch applies a batch: the facts of its file, then each of its
// events in order. A batch of a Legacy file changes nothing but one thing:
// as the start of a new game's file, it ends a login still arriving.
func (s *State) ApplyBatch(b Batch) {
	if b.Unreadable {
		s.unreadable[keyOf(b.File)] = struct{}{}
	} else {
		delete(s.unreadable, keyOf(b.File))
	}
	if s.oldestStart.IsZero() && b.Header.Known {
		s.oldestStart = b.Header.Started
	}
	s.version = versionOf(b.Header)
	k := keyOf(b.File)
	another := !s.file.started || k != s.file.key
	if another && b.File.Part <= 1 && s.current != nil {
		// A login block never spans two files, so one still arriving when
		// a new game's file starts was cut off, and ends there. This comes
		// before the Legacy check: a Legacy file is a new game's too.
		s.current.arriving = false
	}
	s.skipping = isLegacy(b.Header)
	if s.skipping {
		return
	}
	if another {
		s.file = fileFacts{started: true, key: k, part: b.File.Part}
	}
	s.dropped += b.Dropped
	if b.Newest.After(s.asOf) {
		s.asOf = b.Newest
	}
	for _, e := range b.Events {
		s.Apply(e)
	}
}

// versionOf returns the game version a file's header gives: not given when
// the header is not known, or gives a version that is empty or only spaces.
func versionOf(h Header) Opt[string] {
	if !h.Known || blank(h.GameVersion) {
		return Opt[string]{}
	}
	return Some(h.GameVersion)
}

// isLegacy says whether a file's header names a game version below 4.0.0,
// which is the Legacy galaxy. A header not read yet, or a version that does
// not start with a number, is not Legacy.
func isLegacy(h Header) bool {
	if !h.Known {
		return false
	}
	major, _, _ := strings.Cut(strings.TrimSpace(h.GameVersion), ".")
	n, err := strconv.Atoi(major)
	return err == nil && n < 4
}

// Apply applies one event, to the commander of the latest Login. An event
// before any Login, or in a Legacy file, changes nothing but the facts of
// the file.
func (s *State) Apply(e Event) {
	if s.skipping {
		return
	}
	if e.When().After(s.asOf) {
		s.asOf = e.When()
	}
	_, closed := e.(GameClosed)
	s.file.closed = closed
	if l, ok := e.(Login); ok {
		s.login(l)
		return
	}
	s.nameStations(e)
	s.nameExobiologyPlaces(e)
	c := s.current
	if c == nil {
		return
	}
	switch e := e.(type) {
	case GameLoaded:
		c.gameLoaded(s, e)
	case LoginListsArrived:
		c.arriving = false
		if e.Missions.Given {
			c.missions.list(e.At, e.Missions.Value)
		}
	case GameClosed:
		c.arriving = false
	case Located:
		c.located(e)
		c.politics.place(e.System, e.At, e.Politics)
		c.factions.place(e.System, e.At, e.Politics)
		c.signals.place(e.Address, e.System, e.At)
	case Jumped:
		c.politics.place(e.System, e.At, e.Politics)
		c.factions.place(e.System, e.At, e.Politics)
		c.signals.place(e.Address, e.System, e.At)
		c.placeIn(e.System, e.At)
		c.place.Body = ""
		c.place.Docked, c.place.Landed = false, false
		c.clearStation()
	case CarrierJumped:
		c.carrierJumped(e)
		c.politics.place(e.System, e.At, e.Politics)
		c.factions.place(e.System, e.At, e.Politics)
		c.signals.place(e.Address, e.System, e.At)
	case SignalDiscovered:
		c.signals.line(e)
	case Docked:
		c.seen(e.System, e.At)
		c.place.Docked, c.place.Landed = true, false
		c.setStation(e.StationName, e.StationType, e.MarketID)
	case Undocked:
		c.place.Docked = false
		c.clearStation()
	case SupercruiseEntered:
		c.seen(e.System, e.At)
		c.place.Landed = false
		c.place.Body = ""
	case SupercruiseLeft:
		c.seen(e.System, e.At)
		setIfGiven(&c.place.Body, e.Body)
	case BodyApproached:
		c.seen(e.System, e.At)
		c.place.Body = e.Body
	case BodyLeft:
		c.seen(e.System, e.At)
		c.place.Body = ""
	case TouchedDown:
		setIfGiven(&c.place.Body, e.Body)
		if atTheControls(e.PlayerControlled) {
			c.place.Landed = true
		}
	case LiftedOff:
		if atTheControls(e.PlayerControlled) {
			c.place.Landed = false
		}
	case Disembarked:
		c.disembarked(e)
	case Boarded:
		c.seen(e.System, e.At)
		c.place.OnFoot = false
	case Died:
		c.place.Docked, c.place.Landed, c.place.OnFoot = false, false, false
		c.clearStation()
		c.vouchers.die(e.At)
		c.crimes.die()
		c.exobiology.die(e.At)
	case ShipSeen:
		c.fly(e.At, gamedata.Normalize(e.TypeCode), e.TypeCode, Some(e.ShipID), e.ShipName, e.ShipIdent)
		c.firstLoadout(e)
		c.loadouts[e.ShipID] = loadoutOf(e)
	case ShipSwitched:
		code := gamedata.Normalize(e.TypeCode)
		s.nameType(code, e.TypeName)
		c.switchedStorage(e)
		c.fly(e.At, code, e.TypeCode, Some(e.ShipID), Opt[string]{}, Opt[string]{})
		c.ship.switched = true
	case ShipRenamed:
		c.renamed(e)
	case MaterialsListed:
		c.materials.list(e)
	case MaterialsChanged:
		c.materials.change(e)
	case PledgeListed:
		c.materials.powerplay(false)
		c.pledge.listed(e)
	case PledgeJoined:
		c.materials.powerplay(false)
		c.pledge.joined(e)
	case MeritsGained:
		c.materials.powerplay(false)
		c.pledge.gained(e)
	case PowerplayRankChanged:
		c.materials.powerplay(true)
		c.pledge.ranked(e)
	case PledgeLeft:
		c.pledge.left(e)
	case PledgeDefected:
		c.pledge.defected(e)
	case ReputationListed:
		c.reputation.list(e)
	case StatisticsListed:
		c.statistics.list(e)
	case CargoListed:
		c.cargo.apply(e)
	case EngineersListed:
		c.engineers.list(e)
	case EngineerUpdated:
		c.engineers.update(e)
	case RanksListed:
		c.ranks.list(e)
	case RankProgressListed:
		c.ranks.progress(e)
	case Promoted:
		c.ranks.promote(e)
	case MissionAccepted:
		system, station := c.here()
		c.missions.accept(e, system, station)
	case MissionEnded:
		c.missions.end(e)
	case MissionRedirected:
		c.missions.redirect(e)
	case MissionCargoMoved:
		c.missions.cargo(e)
	case VoucherAwarded:
		c.vouchers.award(e)
	case VouchersRedeemed:
		c.vouchers.redeem(e)
	case CrimeCommitted:
		c.crimes.committed(e, s.crimeHere(c))
	case CrimeRecorded:
		c.crimes.recorded(e, s.crimeHere(c))
	case CrimePaid:
		c.crimes.paid(e, s.crimeHere(c))
	case CommodityBought:
		s.bought(c, e)
	case CommoditySold:
		s.sold(c, e)
	case OrganicScanned:
		c.exobiology.scanned(e)
	case OrganicDataSold:
		c.exobiology.sold(e)
	case SurfaceSignalsFound:
		c.exobiology.mapped(e)
	case StoredModulesListed, StoredModuleSold, StoredModuleFetched, ModuleBoughtIntoStorage:
		c.storedModulesEvent(e)
	case ShipRedeemed:
		c.redeemed(e.ShipID)
		c.storedShipsEvent(s, e)
	case StoredShipsListed, ShipBought, ShipSold, ShipTransferStarted:
		c.storedShipsEvent(s, e)
	default:
		c.storageEvent(e)
		c.moduleEvent(e)
	}
}

// login makes the commander of l the current one. Nothing of its state is
// reset but the signals of the system, which a login empties: each other
// part keeps its value until the line that replaces it arrives.
func (s *State) login(l Login) {
	key := accountOf(l)
	c := s.commanders[key]
	if c == nil {
		c = &commanderState{names: map[ShipID]shipNames{}, loadouts: map[ShipID]*heldLoadout{}}
		s.commanders[key] = c
	}
	c.name = l.Name
	c.arriving = true
	c.loaded = false
	c.signals.login(l.At)
	s.current, s.currentKey = c, key
	s.logins = append(s.logins, loginMark{at: l.At, who: key})
	s.file.hasLogin = true
}

// gameLoaded applies a GameLoaded: the credits as of login, whether the
// ship started landed, and the ship when the vessel is one. A login in a
// suit, an SRV, a taxi or a fighter leaves the ship as it was.
func (c *commanderState) gameLoaded(s *State, e GameLoaded) {
	if e.Name != "" {
		c.name = e.Name
	}
	c.loaded = true
	c.credits = Credits{Known: KnownYes, Amount: e.Credits, At: e.At}
	c.place.Landed = e.StartedLanded.Given && e.StartedLanded.Value
	if !e.Vessel.Given || gamedata.VesselKindOf(e.Vessel.Value) != gamedata.VesselShip {
		return
	}
	code := gamedata.Normalize(e.Vessel.Value)
	s.nameType(code, e.VesselName)
	c.fly(e.At, code, e.Vessel.Value, e.ShipID, e.ShipName, e.ShipIdent)
}

// fly makes a ship the one flown, at a time. The name and ident the line
// gives mean what shipNames.with says, and are remembered for the ship's id;
// what they leave as it was is the one the journal gave that id before, or
// not known. When another ship was flown before, the
// ship flown changed then, and the history of the ship flown gains an entry.
// When no ship was known before, this is the first ship the journals held
// show, and the history's first entry: they do not show what was flown or
// fitted earlier. When the ship flown changes, the cargo held is the ship
// left's, and is dropped.
func (c *commanderState) fly(at time.Time, code, written string, id Opt[ShipID], name, ident Opt[string]) {
	entry := flownShip{at: at, code: code, id: id}
	switch {
	case !c.ship.known:
		c.flown = append(c.flown, entry)
	case !entry.is(c.ship.code, c.ship.id):
		c.outfitChanged(at)
		c.flown = append(c.flown, entry)
		c.cargo = heldCargo{}
	}
	var n shipNames
	if id.Given {
		n = c.names[id.Value]
	}
	n = n.with(name, ident)
	if id.Given {
		c.names[id.Value] = n
	}
	c.ship = shipState{known: true, code: code, written: written, id: id, name: n.name, ident: n.ident}
}

// outfitChanged records that a module of the ship flown, or the ship flown,
// changed at a time.
func (c *commanderState) outfitChanged(at time.Time) {
	if at.After(c.outfitChangedAt) {
		c.outfitChangedAt = at
	}
}

// renamed applies a ShipRenamed to the ship it names, flown or not, by the
// rule of shipNames.with.
func (c *commanderState) renamed(e ShipRenamed) {
	n := c.names[e.ShipID].with(e.ShipName, e.ShipIdent)
	c.names[e.ShipID] = n
	if c.ship.known && c.ship.id.Given && c.ship.id.Value == e.ShipID {
		c.ship.name, c.ship.ident = n.name, n.ident
	}
}

// placeIn puts the player in a system, seen at a time.
func (c *commanderState) placeIn(system string, at time.Time) {
	c.hasPlace = true
	c.place.System = system
	c.place.SeenAt = at
}

// seen moves SeenAt to at when a line names the system the player is in.
// Only Located, Jumped and CarrierJumped change the system.
func (c *commanderState) seen(system Opt[string], at time.Time) {
	if c.hasPlace && system.Given && system.Value == c.place.System && at.After(c.place.SeenAt) {
		c.place.SeenAt = at
	}
}

// located applies a Located: the system, the body, and whether the player
// is docked and on foot. An on-foot login inside a station says "not
// docked" and names no station: the station is then its body.
func (c *commanderState) located(e Located) {
	c.placeIn(e.System, e.At)
	c.place.Body = e.Body.Value
	c.place.Docked = e.Docked.Given && e.Docked.Value
	c.place.OnFoot = e.OnFoot.Given && e.OnFoot.Value
	switch {
	case c.place.Docked:
		c.setStation(e.StationName.Value, e.StationType, e.MarketID)
	case c.place.OnFoot && e.BodyType.Value == "Station" && e.Body.Value != "":
		c.setStation(e.Body.Value, Opt[string]{}, e.MarketID)
	default:
		c.clearStation()
	}
}

// carrierJumped applies a CarrierJumped: the carrier moved the player to
// another system. A player docked on it stays docked.
func (c *commanderState) carrierJumped(e CarrierJumped) {
	c.placeIn(e.System, e.At)
	c.place.Body = e.Body.Value
	if e.Docked.Given && e.Docked.Value {
		c.place.Docked = true
		c.setStation(e.StationName.Value, e.StationType, e.MarketID)
	}
}

// disembarked applies a Disembarked: the player is on foot, from a ship, an
// SRV or a taxi alike.
func (c *commanderState) disembarked(e Disembarked) {
	c.seen(e.System, e.At)
	c.place.OnFoot = true
	setIfGiven(&c.place.Body, e.Body)
	if e.OnStation.Given && e.OnStation.Value && e.StationName.Given {
		c.setStation(e.StationName.Value, e.StationType, e.MarketID)
	}
}

// setStation names the station, with its market. A type or a market not
// given is kept when the station is the same one, and cleared otherwise.
func (c *commanderState) setStation(name string, kind Opt[string], market Opt[MarketID]) {
	switch {
	case kind.Given:
		c.stType = kind.Value
	case name != c.station:
		c.stType = ""
	}
	switch {
	case market.Given:
		c.market = market
	case name != c.station:
		c.market = Opt[MarketID]{}
	}
	c.station = name
}

func (c *commanderState) clearStation() { c.station, c.stType, c.market = "", "", Opt[MarketID]{} }

// atTheControls says whether a touchdown or a liftoff was the player's: a
// line that does not say is.
func atTheControls(playerControlled Opt[bool]) bool {
	return !playerControlled.Given || playerControlled.Value
}

func setIfGiven(dst *string, v Opt[string]) {
	if v.Given {
		*dst = v.Value
	}
}

// Commander returns the current commander's name; ok is false before any
// Login.
func (s *State) Commander() (name string, ok bool) {
	if s.current == nil {
		return "", false
	}
	return s.current.name, true
}

// LoginArriving says whether the current commander's login is still
// arriving: from its Login until the LoginListsArrived of the same block,
// a GameClosed, or the start of a file that is not a continued part.
func (s *State) LoginArriving() bool {
	return s.current != nil && s.current.arriving
}

// Game returns the game's state, from the newest file applied: closed when
// it ends in a GameClosed; open when it is a continued part, which holds no
// Login and is written by a running game; starting when it holds no Login
// yet, an empty file included; open otherwise.
func (s *State) Game() GameState {
	switch {
	case s.file.closed:
		return GameIsClosed
	case s.file.part > 1:
		return GameIsOpen
	case !s.file.hasLogin:
		return GameIsStarting
	}
	return GameIsOpen
}

// AsOf returns the time of the newest line applied, zero when none was.
func (s *State) AsOf() time.Time { return s.asOf }

// Place returns where the current commander is. The station is named only
// while the player is docked or on foot.
func (s *State) Place() Place {
	c := s.current
	if c == nil || !c.hasPlace {
		return Place{Known: s.reason(c, false)}
	}
	p := c.place
	p.Known = KnownYes
	if p.Docked || p.OnFoot {
		p.Station, p.StationType = s.stationShown(c.station), c.stType
	}
	return p
}

// Ship returns the ship the current commander flies.
func (s *State) Ship() ShipIdentity {
	c := s.current
	if c == nil || !c.ship.known {
		return ShipIdentity{Known: s.reason(c, true)}
	}
	sh := c.ship
	return ShipIdentity{
		Known:    KnownYes,
		TypeCode: sh.code,
		TypeName: s.typeName(sh.code, sh.written),
		ID:       sh.id,
		Name:     sh.name,
		Ident:    sh.ident,
	}
}

// Credits returns the current commander's credits as of the latest login.
func (s *State) Credits() Credits {
	c := s.current
	if c == nil || c.credits.Known != KnownYes {
		return Credits{Known: s.reason(c, true)}
	}
	return c.credits
}

// Warnings returns the warnings of the state itself: lines that could not
// be decoded, files that could not be read, a login still arriving.
func (s *State) Warnings() []Warning {
	var w []Warning
	if s.dropped > 0 {
		w = append(w, Warning{Kind: WarnLinesDropped, Count: s.dropped})
	}
	if n := len(s.unreadable); n > 0 {
		w = append(w, Warning{Kind: WarnFilesUnreadable, Count: n})
	}
	if s.LoginArriving() {
		w = append(w, Warning{Kind: WarnLoginArriving})
	}
	return w
}

// reason says why a part of the current commander was not found. During a
// login still arriving the game has not written it yet; for a part the
// login's GameLoaded writes (written), only until that line has come.
// Otherwise it is the reason the walk back ended.
func (s *State) reason(c *commanderState, written bool) Known {
	if c != nil && c.arriving && (!written || !c.loaded) {
		return NotWrittenYet
	}
	return s.missing
}

// walkStoppedAtLookBack says whether the walk into older files ended at the
// look-back cap, and so not at the oldest journal file on the PC. It is the
// one place that judges it, for every figure that says where it counts from.
func (s *State) walkStoppedAtLookBack() bool {
	return s.missing == BeyondLookBack
}

// statusJudgement is what Status.json adds to the state: the credits and
// the legal state, and the warnings about the file.
type statusJudgement struct {
	credits  Credits
	legal    LegalState
	warnings []Warning
}

// judgeStatus judges Status.json against the state. The file supplies the
// balance and the legal state and nothing else:
//
//   - The credits are those of the latest login, or the file's balance when
//     the file holds one and is not older than that login's GameLoaded.
//   - The legal state is the file's word, as written, when it holds one
//     that is not empty or only spaces. A word not in AllLegalStateWords,
//     compared without regard to case, is still passed on, with a
//     WarnLegalStateNotListed. Otherwise it is not written yet: only the
//     running game writes it.
//   - A file stamped while another commander was playing is discarded, with
//     a warning. A file not ready or unusable is a warning (sideFileWarnings).
func (s *State) judgeStatus(f SideFile[Status]) statusJudgement {
	j := statusJudgement{credits: s.Credits(), legal: LegalState{Known: NotWrittenYet}}
	switch f.State {
	case SidePresent:
		if s.current == nil {
			break // no commander to serve it to
		}
		owner, known := s.ownerAt(f.At)
		if known && owner != s.currentKey {
			j.warnings = append(j.warnings, Warning{Kind: WarnSideFileOfAnotherCommander, File: StatusSideFile})
			break
		}
		v := f.Value
		fresh := j.credits.Known == KnownYes && !f.At.Before(j.credits.At)
		ours := j.credits.Known != KnownYes && known
		if v.HasBalance && (fresh || ours) {
			j.credits = Credits{Known: KnownYes, Amount: v.Balance, At: f.At, FromStatusFile: true}
		}
		if v.HasLegalState && strings.TrimSpace(v.LegalState) != "" {
			j.legal = LegalState{Known: KnownYes, Value: v.LegalState, At: f.At}
			if !legalStateListed(v.LegalState) {
				j.warnings = append(j.warnings, Warning{Kind: WarnLegalStateNotListed})
			}
		}
	default:
		j.warnings = append(j.warnings, sideFileWarnings(f.State, StatusSideFile)...)
	}
	return j
}

// creditsWarnings returns the warnings StatusView carries in its Meta for
// its credits: a WarnCreditsFromLogin when they are known and are the latest
// login's balance, to which no journal line after the login is applied. It
// holds no value.
func creditsWarnings(c Credits) []Warning {
	if c.Known != KnownYes || c.FromStatusFile {
		return nil
	}
	return []Warning{{Kind: WarnCreditsFromLogin}}
}

// sideFileWarnings returns the warnings a side file's state gives, the one
// place that decides it for the five judges: a file not ready gives
// WarnSideFileNotReady and a file unusable WarnSideFileUnusable, each naming
// the file; a file absent or present gives none. A judge judges what a file
// not ready or unusable supplies alike, as nothing read from it.
func sideFileWarnings(state SideState, file SideFileKind) []Warning {
	switch state {
	case SideNotReady:
		return []Warning{{Kind: WarnSideFileNotReady, File: file}}
	case SideUnusable:
		return []Warning{{Kind: WarnSideFileUnusable, File: file}}
	}
	return nil
}

// ownerAt returns the commander who was playing at a time: the commander of
// the latest Login at or before it. known is false when no Login held is.
func (s *State) ownerAt(at time.Time) (who account, known bool) {
	for i := len(s.logins) - 1; i >= 0; i-- {
		if !s.logins[i].at.After(at) {
			return s.logins[i].who, true
		}
	}
	return account{}, false
}
