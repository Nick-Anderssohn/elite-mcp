package commander

import (
	"slices"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// Known says whether a part of a view was found, and when it was not, why.
//
// What was not found is never reported as empty: a part whose Known is not
// KnownYes holds no value, and says which of the reasons applies. The zero
// value is none of them, so a part that was never filled in claims nothing.
type Known int

// Whether a part was found, and the reasons it may not have been.
const (
	// KnownYes is a part that was found.
	KnownYes Known = iota + 1
	// NotInJournals is a part that no journal file on this PC holds: the
	// walk back read every file.
	NotInJournals
	// BeyondLookBack is a part that no journal file of the last LookBack
	// holds: the walk back stopped at the cap.
	BeyondLookBack
	// NotWrittenYet is a part the game has not written yet: a login that
	// is still arriving, or a value only the running game writes.
	NotWrittenYet
	// NotKnownSinceAChange is a part of the ship's loadout that a change
	// since the game's last loadout line leaves unknown, and that the game's
	// next loadout line states: the engineering of a module bought, the
	// modified values and the experimental effect of a module retrieved,
	// whether a module that entered a slot is on and its priority. It is
	// never guessed. A stored module's engineering is not known for the same
	// reasons, carried from the slot it left, or because no loadout held
	// shows it; and its experimental effect is not known when it came from a
	// list of stored modules, which states none.
	NotKnownSinceAChange
	// NotInTable is a figure the game does not state and no table of
	// gamedata holds for the code at hand, such as the capacity of a stock
	// power plant whose code the table lacks.
	NotInTable
	// NotLookedFor is a part no need of the question looks for, and that is
	// not in the journal files read so far, while older files are left: the
	// details of a mission the login's list named as failed.
	NotLookedFor
	// PowerPlantNotListed is a power draw from a ModulesInfo.json that does
	// not list the ship's power plant in its slot, or with no loadout or no
	// power plant held to check it against: every ship's file lists its
	// power plant, so the file was last written in another vessel, such as
	// the SRV or a fighter, and is not used.
	PowerPlantNotListed
	// PowerFileOfAnotherShip is a power draw from a ModulesInfo.json that the
	// journals show was written while the player's ship was another than the
	// one flown now, in that ship or in its SRV or fighter: its figures are
	// not this ship's, and it is not used.
	PowerFileOfAnotherShip
	// NotTheShipFlown is a power draw of a ship in storage, named by its id:
	// the game keeps one ModulesInfo.json, written for the ship the player is
	// aboard, so the draw is the ship flown's alone, and none is given for
	// another ship.
	NotTheShipFlown
	// MarketIDNotGiven is a judgement of whether a market file is of the
	// station the player is at that the file's market id, or the station's,
	// which no journal line gave, leaves open: the judgement is by market id
	// alone, never by a name.
	MarketIDNotGiven
)

// String returns the value's name, for logs and test failures.
func (k Known) String() string {
	switch k {
	case KnownYes:
		return "known"
	case NotInJournals:
		return "not in any journal file"
	case BeyondLookBack:
		return "not in the look-back"
	case NotWrittenYet:
		return "not written yet"
	case NotKnownSinceAChange:
		return "not known since a change"
	case NotInTable:
		return "not in a table"
	case NotLookedFor:
		return "not looked for"
	case PowerPlantNotListed:
		return "power plant not listed"
	case PowerFileOfAnotherShip:
		return "power file of another ship"
	case NotTheShipFlown:
		return "not the ship flown"
	case MarketIDNotGiven:
		return "market id not given"
	}
	return "unknown Known"
}

// GameState is the game's state, read from the journal alone. Status.json
// is never used for it: the game writes the same file closed, at the menu
// and during a login.
type GameState int

// The game's states. The names say "Is" because GameClosed is the event of
// the Shutdown line.
const (
	// GameIsClosed is a newest journal file that ends in a GameClosed.
	GameIsClosed GameState = iota + 1
	// GameIsStarting is a newest journal file that is empty or holds no
	// Login yet.
	GameIsStarting
	// GameIsOpen is every other case. A game that crashed is open too: it
	// wrote no GameClosed.
	GameIsOpen
)

// String returns the state's name, for logs and test failures.
func (g GameState) String() string {
	switch g {
	case GameIsClosed:
		return "closed"
	case GameIsStarting:
		return "starting"
	case GameIsOpen:
		return "open"
	}
	return "unknown game state"
}

// WarningKind is what a warning is about. statetools owns its words.
type WarningKind int

// The kinds of warning.
const (
	// WarnLinesDropped is lines of the journal files held that could not be
	// decoded. Warning.Count says how many.
	WarnLinesDropped WarningKind = iota + 1
	// WarnFilesUnreadable is journal files that could not be read.
	// Warning.Count says how many.
	WarnFilesUnreadable
	// WarnLoginArriving is a login whose lines are still arriving: parts of
	// the view are from before it.
	WarnLoginArriving
	// WarnSideFileNotReady is a side file that stayed empty, unreadable or
	// not whole through every try: the game was writing it. Warning.File says
	// which.
	WarnSideFileNotReady
	// WarnSideFileOfAnotherCommander is a side file discarded because
	// another commander was playing when it was written. Warning.File says
	// which.
	WarnSideFileOfAnotherCommander
	// WarnFiguresOlderThanModules is a loadout whose modules changed after
	// the game's last loadout line: the ship's figures (jump range, masses,
	// capacities) are that line's, older than the modules shown.
	// Loadout.AsOf and Loadout.ModulesChangedAt say from when.
	WarnFiguresOlderThanModules
	// WarnPowerDrawStale is a power draw from a ModulesInfo.json written
	// before a module was bought, sold, swapped, stored, retrieved or
	// engineered, or the ship was switched: the figure may be out of date.
	WarnPowerDrawStale
	// WarnModuleNotInTable is modules whose code no table holds, fitted ones
	// that are not cosmetic and stored ones alike: each is shown by its code
	// alone, and its row says InTable is false. Warning.Count says how many.
	WarnModuleNotInTable
	// WarnRoutePlottedElsewhere is a route the player is not on: it was
	// plotted from another system, and no jumps left are given.
	WarnRoutePlottedElsewhere
	// WarnMaterialNotInTable is materials whose symbol no table holds: each
	// is shown by its symbol alone, with no cap. Warning.Count says how many.
	WarnMaterialNotInTable
	// WarnMaterialUnsure is a material whose row in the table is in doubt:
	// it has no cap. Warning.Symbol names it and Warning.Reason says why.
	WarnMaterialUnsure
	// WarnCargoFileOfTheSRV is a Cargo.json that lists the SRV's hold, not
	// the ship's: it was not used, and the ship's cargo is the last a journal
	// line listed, older than the file.
	WarnCargoFileOfTheSRV
	// WarnEngineerNotInTable is engineers whose id no table holds: each is
	// shown by the name the journal gives. Warning.Count says how many.
	WarnEngineerNotInTable
	// WarnEngineerStageUnknown is engineers whose stage, as the game wrote
	// it, is not in the closed list of stages: each is shown with the game's
	// word. Warning.Count says how many.
	WarnEngineerStageUnknown
	// WarnEngineerUnsure is an engineer whose row in the table is in doubt.
	// Warning.Engineer names them and Warning.Reason says why.
	WarnEngineerUnsure
	// WarnOfferUnsure is a pair of an engineer and a module group whose row
	// in the table of who works on what is in doubt. Warning.Engineer and
	// Warning.Group name it and Warning.Reason says why.
	WarnOfferUnsure
	// WarnBlueprintNotInTable is modules shown whose blueprint the
	// blueprints table finds neither by its id nor by its name: each is shown
	// by the journal's name alone. Warning.Count says how many. commander
	// never gives it: statetools, which looks a shown blueprint up, does.
	WarnBlueprintNotInTable
	// WarnRankNotInTable is ladders whose rank, as the journal gives it, is a
	// number the rank names table does not hold: each is shown by its number
	// alone. Warning.Count says how many.
	WarnRankNotInTable
	// WarnMissionWithoutDetails is missions shown without their details: the
	// login's list named them, and the line the game wrote when each was
	// accepted is not in the journal files read. Each is shown with its name,
	// status and expiry alone. Warning.Count says how many.
	WarnMissionWithoutDetails
	// WarnRedemptionsNamingNoFaction is parts of redemptions of bounties or
	// combat bonds, since the vouchers count from, that named no faction:
	// each took from no faction's estimate, so the estimate may still hold
	// vouchers they paid. Warning.Count says how many.
	WarnRedemptionsNamingNoFaction
	// WarnStationNotNamed is stored ships or modules at a station whose name
	// no journal line applied gives with its market id: each is shown by its
	// system alone. Warning.Count says how many. commander never puts it in
	// a Meta: an answer gives it for what it shows.
	WarnStationNotNamed
	// WarnStoredEngineeringNotKnown is stored modules whose engineering is
	// not known: each was stored out of a slot whose engineering was not
	// known, or that no loadout held shows. The game's next list of stored
	// modules states it. Warning.Count says how many. commander never puts
	// it in a Meta: an answer gives it for what it shows.
	WarnStoredEngineeringNotKnown
	// WarnLegalStateNotListed is a legal state whose word, as Status.json
	// gives it, is not one of AllLegalStateWords: it is passed on as the game
	// wrote it. The warning holds no word.
	WarnLegalStateNotListed
	// WarnRankRewardNotCounted is materials shown while the player's
	// Powerplay rank changed after the game's last list of them: the game
	// writes no journal line for the materials of a rank reward, so one
	// claimed since is not in the counts. It holds no count and no value: the
	// server cannot know whether a reward was claimed, nor what it held.
	// commander puts it in the Meta of MaterialsView and of
	// EngineeringInputsView when their materials are known.
	WarnRankRewardNotCounted
	// WarnGameNewerThanChecked is journals of a newer update of the game
	// than gamedata.CheckedGameVersion, the one the server's tables and rule
	// texts were checked against: what the server knows of the game may no
	// longer match it. It holds no value, not the version read. commander
	// puts it once in the Meta of every view, when the newest journal file
	// held has a known header whose version gamedata.NewerUpdateThanChecked
	// says is newer; a header not known and a file of the Legacy galaxy give
	// none.
	WarnGameNewerThanChecked
	// WarnSideFileUnusable is a side file that was whole and that the server
	// cannot read: it lacks something the server requires, or holds a value
	// of a kind it does not expect (SideUnusable). Warning.File says which.
	// What the file supplies is judged as for a file not ready.
	WarnSideFileUnusable
	// WarnSignalTypeNotListed is rows of the signals of the system whose type,
	// as the game wrote it, is not one of AllSignalTypes: each is shown by the
	// game's word for its type, with no name. Warning.Count says how many. It
	// holds no word. commander never puts it in a Meta: an answer gives it for
	// the rows it shows, through SignalWarnings.
	WarnSignalTypeNotListed
	// WarnCrimeLinesNotRead is crime lines, since the fines and bounties count
	// from, that gave nothing the server reads: neither a faction with a fine
	// or a bounty above zero, nor an entry of a Jurisdictions list.
	// Warning.Count says how many. commander puts it in the Meta of
	// FinesAndBountiesView alone, when the view is known.
	WarnCrimeLinesNotRead
	// WarnPaymentsMatchingNothing is payment lines, since the fines and
	// bounties count from, that cleared no row of the estimate. Warning.Count
	// says how many. commander puts it in the Meta of FinesAndBountiesView
	// alone, when the view is known.
	WarnPaymentsMatchingNothing
	// WarnDeathsNotFollowed is deaths after the earliest crime line of the
	// rows and records of the fines and bounties: the server does not follow
	// what a death clears. Warning.Count says how many. commander puts it in
	// the Meta of FinesAndBountiesView alone, when the view is known.
	WarnDeathsNotFollowed
	// WarnCreditsFromLogin is credits that are the latest login's balance,
	// not Status.json's: no journal line after the login is applied to them,
	// so lines that moved credits since are not in them. It holds no value.
	// commander puts it in the Meta of StatusView alone, when the credits
	// are known and come from the login.
	WarnCreditsFromLogin
)

// String returns the kind's name, for logs and test failures.
func (k WarningKind) String() string {
	switch k {
	case WarnLinesDropped:
		return "lines dropped"
	case WarnFilesUnreadable:
		return "files unreadable"
	case WarnLoginArriving:
		return "login arriving"
	case WarnSideFileNotReady:
		return "side file not ready"
	case WarnSideFileOfAnotherCommander:
		return "side file of another commander"
	case WarnFiguresOlderThanModules:
		return "figures older than modules"
	case WarnPowerDrawStale:
		return "power draw stale"
	case WarnModuleNotInTable:
		return "module not in table"
	case WarnRoutePlottedElsewhere:
		return "route plotted elsewhere"
	case WarnMaterialNotInTable:
		return "material not in table"
	case WarnMaterialUnsure:
		return "material unsure"
	case WarnCargoFileOfTheSRV:
		return "cargo file of the SRV"
	case WarnEngineerNotInTable:
		return "engineer not in table"
	case WarnEngineerStageUnknown:
		return "engineer stage unknown"
	case WarnEngineerUnsure:
		return "engineer unsure"
	case WarnOfferUnsure:
		return "offer unsure"
	case WarnBlueprintNotInTable:
		return "blueprint not in table"
	case WarnRankNotInTable:
		return "rank not in table"
	case WarnMissionWithoutDetails:
		return "mission without details"
	case WarnRedemptionsNamingNoFaction:
		return "redemptions naming no faction"
	case WarnStationNotNamed:
		return "station not named"
	case WarnStoredEngineeringNotKnown:
		return "stored engineering not known"
	case WarnLegalStateNotListed:
		return "legal state not listed"
	case WarnRankRewardNotCounted:
		return "rank reward not counted"
	case WarnGameNewerThanChecked:
		return "game newer than checked"
	case WarnSideFileUnusable:
		return "side file unusable"
	case WarnSignalTypeNotListed:
		return "signal type not listed"
	case WarnCrimeLinesNotRead:
		return "crime lines not read"
	case WarnPaymentsMatchingNothing:
		return "payments matching nothing"
	case WarnDeathsNotFollowed:
		return "deaths not followed"
	case WarnCreditsFromLogin:
		return "credits from login"
	}
	return "unknown warning kind"
}

// SideFileKind names a side file, without its file name: journal owns
// that, statetools the words.
type SideFileKind int

// The side files read.
const (
	// StatusSideFile is Status.json.
	StatusSideFile SideFileKind = iota + 1
	// ModulePowerSideFile is ModulesInfo.json.
	ModulePowerSideFile
	// RouteSideFile is NavRoute.json.
	RouteSideFile
	// CargoSideFile is Cargo.json.
	CargoSideFile
	// MarketSideFile is Market.json.
	MarketSideFile
)

// Warning is one warning, as data: its kind and its figures. It never holds
// a journal value: its words are the table's, never a line's.
type Warning struct {
	Kind WarningKind
	// Count is for WarnLinesDropped, WarnFilesUnreadable, WarnModuleNotInTable,
	// WarnMaterialNotInTable, WarnEngineerNotInTable,
	// WarnEngineerStageUnknown, WarnBlueprintNotInTable, WarnRankNotInTable,
	// WarnMissionWithoutDetails, WarnRedemptionsNamingNoFaction,
	// WarnStationNotNamed, WarnStoredEngineeringNotKnown,
	// WarnSignalTypeNotListed, WarnCrimeLinesNotRead,
	// WarnPaymentsMatchingNothing and WarnDeathsNotFollowed.
	Count int
	File  SideFileKind // for the side-file kinds
	// Symbol is for WarnMaterialUnsure: the material's symbol, from the
	// materials table.
	Symbol string
	// Engineer is for WarnEngineerUnsure and WarnOfferUnsure: the engineer's
	// id, from the engineers table. Group is for WarnOfferUnsure: the module
	// group of the pair.
	Engineer EngineerID
	Group    gamedata.ModuleGroup
	// Reason is for the kinds of a row in doubt: why, from the table.
	Reason string
}

// ReadCounts is what one call read.
type ReadCounts struct {
	Lines       int // journal lines read, decoded or not
	Dropped     int // of those, lines that could not be decoded
	FilesWalked int // journal files read from, wholly or in part
}

// Meta is what every view carries beside its part of the state. Later
// cycles add views and warning kinds; they do not change Meta.
type Meta struct {
	// AsOf is the time of the newest journal line read, in UTC; zero when
	// none was.
	AsOf time.Time
	// TakenAt is the clock's time when the view was taken.
	TakenAt time.Time
	// Game is the game's state.
	Game GameState
	// LoginArriving is true from a Login until the LoginListsArrived of the
	// same block: parts of the view are then from before the login.
	LoginArriving bool
	// Warnings are data, not words.
	Warnings []Warning
	// Counts is what the call that took the view read.
	Counts ReadCounts
}

// Age is TakenAt minus AsOf, and never below zero: a line's timestamp can
// be up to a second ahead of the PC's clock. It is zero when no line was
// read.
func (m Meta) Age() time.Duration {
	if m.AsOf.IsZero() {
		return 0
	}
	return max(m.TakenAt.Sub(m.AsOf), 0)
}

// Place is where the player is. Its values are set only when Known is
// KnownYes; Body, Station and StationType are empty when there is none.
type Place struct {
	Known       Known
	System      string
	SeenAt      time.Time // when the journal last placed the player in System
	Body        string
	Station     string
	StationType string
	Docked      bool
	Landed      bool
	OnFoot      bool
}

// PlaceView answers where the player is.
type PlaceView struct {
	Meta
	Place
}

// ShipIdentity is which ship the player flies. Its values are set only when
// Known is KnownYes.
type ShipIdentity struct {
	Known Known
	// TypeCode is the game's code of the ship's type, in normal form.
	TypeCode string
	// TypeName is the latest display name the journal gave for TypeCode,
	// or the code as the journal wrote it when it gave none.
	TypeName string
	ID       Opt[ShipID]
	// Name is the ship's name: given and empty when the ship has none, which
	// the player has not named; not given when the journals read have not
	// said. Never only spaces.
	Name Opt[string]
	// Ident is the ship's ident: the player's own, or the one the game gave
	// the ship. Never given and empty.
	Ident Opt[string]
}

// Credits is the commander's credit balance.
type Credits struct {
	Known  Known
	Amount int64
	// At is the time of the line or file the amount was taken from.
	At time.Time
	// FromStatusFile is true when the amount is the balance of Status.json,
	// false when it is that of the latest login.
	FromStatusFile bool
}

// LegalState is the player's legal state, as the game names it. Only the
// running game writes it.
type LegalState struct {
	Known Known
	// Value is the game's word, as Status.json wrote it: never mapped to
	// another, and never empty or only spaces. A word not in
	// AllLegalStateWords is kept, and the view carries a
	// WarnLegalStateNotListed.
	Value string
	At    time.Time // the time of the Status.json it was read from
}

// AllLegalStateWords returns the closed list of the words the server knows
// for the legal state of Status.json. The first seven, Clean to Warrant, are
// the words Frontier's journal manual lists, spelled and ordered as it lists
// them; Allied and Thargoid, the last two, are in the community's
// documentation of the journal. Neither says what any of them means. Each
// call returns a new slice.
func AllLegalStateWords() []string {
	return []string{"Clean", "IllegalCargo", "Speeding", "Wanted", "Hostile", "PassengerWanted", "Warrant", "Allied", "Thargoid"}
}

// legalStateListed says whether a word is one of AllLegalStateWords,
// compared without regard to case.
func legalStateListed(word string) bool {
	return slices.ContainsFunc(AllLegalStateWords(), func(w string) bool { return strings.EqualFold(w, word) })
}

// StatusView answers who, where and in what the player is, and with how
// many credits.
type StatusView struct {
	Meta
	Commander  string // the commander's name; empty when no login was found
	Place      Place
	Ship       ShipIdentity
	Credits    Credits
	LegalState LegalState
}

// LoadoutView answers what is fitted to a ship, what its modules draw and
// what its power plant gives: the ship the player flies, or the ship a
// question names by its id. Whose says which of the four cases of whoseShip
// the view is of; a view of Tracker.Loadout is of TheShipFlown. A view of a
// ship in storage has the stored ship, its loadout and its capacity, and a
// draw of NotTheShipFlown, with no figure and no module's PowerMW. A view of
// NotThePlayersShip or ShipCannotBeTold holds no ship, no loadout and no
// power: its parts are the zero value, and only its Meta is set.
type LoadoutView struct {
	Meta
	Whose   WhoseShip
	Ship    ShipIdentity
	Loadout Loadout
	Power   Power
}

// RouteView answers the route plotted in the galaxy map.
type RouteView struct {
	Meta
	Route PlottedRoute
}

// MaterialsView answers what materials the player holds, and how much more
// of each they can hold. Its Meta carries no warning about a material: an
// answer adds MaterialWarnings of the materials it shows. It carries a
// WarnRankRewardNotCounted when the materials are known and the Powerplay
// rank changed since the list.
type MaterialsView struct {
	Meta
	Materials Materials
}

// EngineersView answers the player's progress with the engineers. Its Meta
// carries no warning about an engineer: an answer adds EngineerWarnings of
// what it shows.
type EngineersView struct {
	Meta
	Engineers Engineers
}

// EngineeringInputsView is what an engineering plan starts from: the ship the
// player flies and its loadout, the materials held and the progress with the
// engineers, taken from one snapshot, so that the three parts are of one
// moment. Each part says whether it is known, as in its own view: Loadout as
// in LoadoutView, Materials as in MaterialsView, Engineers as in
// EngineersView. The loadout carries no module's power draw: the view reads
// no side file.
//
// Its Meta carries no warning about the loadout, a material or an engineer:
// an answer adds the warnings of what it shows, through MaterialWarnings and
// EngineerWarnings. It carries a WarnRankRewardNotCounted as MaterialsView
// does.
//
// Whose says whose ship the ship and the loadout are, as in LoadoutView: a
// view of Tracker.EngineeringInputs is of TheShipFlown. The materials and the
// engineers are the player's whatever the ship. A view of NotThePlayersShip or
// ShipCannotBeTold holds no ship and no loadout.
type EngineeringInputsView struct {
	Meta
	Whose     WhoseShip
	Ship      ShipIdentity
	Loadout   Loadout
	Materials Materials
	Engineers Engineers
}

// RanksView answers the player's pilot ranks, how far they are toward the
// next rank of each ladder, and their reputation with the superpowers. Its
// Meta carries a WarnRankNotInTable when a rank shown is a number the rank
// names table does not hold.
type RanksView struct {
	Meta
	Ranks      Ranks
	Reputation Reputation
}

// PledgeView answers the player's Powerplay pledge: the Power, the rank, the
// merits, and the merits of the current cycle.
type PledgeView struct {
	Meta
	Pledge Pledge
}

// PoliticsView answers the politics of the system the player is in, with
// what their Powerplay pledge adds.
type PoliticsView struct {
	Meta
	Politics SystemPolitics
}

// SignalsView answers which signals the game has listed for the system the
// player is in. Its Meta carries no warning about a row: an answer adds
// SignalWarnings of the rows it shows.
type SignalsView struct {
	Meta
	Signals Signals
}

// MissionsView answers which missions the player has, where they send the
// player and when each expires. Its Meta carries a WarnMissionWithoutDetails
// when a mission shown has no details.
type MissionsView struct {
	Meta
	Missions Missions
}

// VouchersView answers how much the player holds in unclaimed bounties and
// combat bonds, by faction: an estimate. Its Meta carries a
// WarnRedemptionsNamingNoFaction when a redemption since the ledger counts
// from named no faction for part of what it paid.
type VouchersView struct {
	Meta
	Vouchers Vouchers
}

// FinesAndBountiesView answers what fines and bounties are on the player: an
// estimate from the lines of the old form, and the records of the lines of
// the new form. Its Meta carries a WarnCrimeLinesNotRead, a
// WarnPaymentsMatchingNothing and a WarnDeathsNotFollowed, each when the view
// is known and its count is above zero.
type FinesAndBountiesView struct {
	Meta
	FinesAndBounties FinesAndBounties
}

// TradesView answers which market purchases and sales the player made: the
// trades the journal files inside the look-back hold, which SummariseTrades
// works the figures of the trade log out of. Its Meta carries no warning of
// its own.
type TradesView struct {
	Meta
	MarketTrades MarketTrades
}

// ExobiologyView answers what the player sampled, analysed and sold of the
// life on bodies: the exobiology ledger, for the bodies a query keeps, with
// every figure and sum worked out, so that a tool adds nothing up. Its Meta
// carries no warning of its own.
type ExobiologyView struct {
	Meta
	Exobiology ExobiologyLedger
}

// StatisticsView answers the game's own lifetime statistics of the player, as
// of its last line of them, which ChooseStatistics picks the sections of an
// answer out of. Its Meta carries no warning of its own.
type StatisticsView struct {
	Meta
	Statistics Statistics
}

// FactionReputationView answers the player's reputation with the minor
// factions a query keeps: the last figure the journal files inside the
// look-back hold for each. Its Meta carries no warning of its own.
type FactionReputationView struct {
	Meta
	Factions FactionReputations
}

// MarketView answers the commodity market the player last opened, of
// whatever station it is, and whether the player is at that station now.
type MarketView struct {
	Meta
	Market Market
}

// JumpShipView answers what a jump of a ship depends on: of the ship the player
// flies, or of the ship a question names by its id. Whose says which of the
// four cases of whoseShip the view is of. A ship whose loadout is not held
// gives its identity, and the reason on every figure; its hold is judged by
// itself. A view of NotThePlayersShip or ShipCannotBeTold holds no ship, no
// figure and no hold, and no reason: only its Meta is set.
//
// Its Meta carries no warning about the loadout: the time of the last module
// change is among the figures, and a figure that is not known says why. A view
// of a ship in storage carries no warning of Cargo.json.
type JumpShipView struct {
	Meta
	Whose   WhoseShip
	Ship    ShipIdentity
	Figures JumpFigures
	Hold    JumpHold
}

// CargoView answers which ship the player flies, what its hold holds, how
// much room is left in it, how much of it is stolen, and the player's legal
// state.
type CargoView struct {
	Meta
	// Ship is the ship flown, whose hold this is, from the same snapshot.
	Ship     ShipIdentity
	Cargo    Cargo
	Capacity HoldCapacity
	// RoomT is Capacity.Tons minus Cargo.UsedT: given when both are known
	// and the hold holds no more than its capacity, which a capacity older
	// than the cargo can show.
	RoomT      Opt[int]
	LegalState LegalState
}
