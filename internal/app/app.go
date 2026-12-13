package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/buildinfo"
	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/config"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/journal"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// instructions is the server-level text a client shows the model. Key words
// come first. It names each kind of search the tools make, the stations by
// government or prohibited commodity and the systems by a
// minor faction present, absent or in control among them, one named
// station's market and the goods it prohibits, every minor faction of one
// system, the distance, and the kind of question each state tool answers,
// the engineering plan, the material trade, what the player can synthesise,
// the missions, the pilot ranks and the reputation with the superpowers, the
// unclaimed vouchers, the fines and bounties on the player, the trade log of
// the player's market purchases and sales, their profit and the prices
// smuggled goods fetched, the prices, stock and demand at the last commodity
// market opened, the ships and modules in storage, the Powerplay
// pledge, and the politics and the signals of the system the player is in
// among them. It says to tell the user what a
// state answer says the player can do to refresh a value the question needs.
// It says where a search starts: from the system the user names, or else
// from the system the player is in; and where a search by Powerplay role
// takes its Power from when none is named.
const instructions = "Elite Dangerous search and player-state server: finds stations near a star system, " +
	"such as the nearest one with a given service, material trader, technology broker, large landing pad, government or prohibited commodity; " +
	"commodity markets to buy or sell at;" + stationMarketWords + " " +
	"stations whose shipyard or outfitting sells given ships and modules; " +
	"planets, moons and stars by raw material, surface signal, ring hotspot or kind of body; " +
	"stars by kind, such as neutron stars or stars to scoop fuel from, and the main star a ship arrives at; " +
	"and star systems by faction state" +
	", by a minor faction present, absent or in control" +
	", allegiance, security level or Powerplay" +
	"; and every minor faction of one system" +
	". " +
	"It also gives the straight-line distance between two systems and the least number of jumps at a jump range. " +
	"Search data comes from Spansh (spansh.co.uk) and is reported by players, " +
	"so it can be hours or days old: every row says when it was updated, and an answer should say how old its data is. " +
	"commander_status, where the player is right now, what ship they are flying and how many credits they have; " +
	"ship_loadout, what is fitted to that ship: modules, engineering, jump range, and the power its modules draw against what its power plant gives; " +
	"plotted_route, how many jumps are left on the route plotted in the galaxy map and which stars on it to scoop fuel from; " +
	"materials, how many of each raw, manufactured and encoded material the player holds, its cap and the room left; " +
	"ship_cargo, what is in the cargo hold, how much room is left, which goods are stolen and the player's legal state;" + marketWords + " " +
	"engineers, which engineers the player has met, been invited by or unlocked, at what rank, " +
	"where each is, how to unlock them, and which kinds of module each works on, to which grade; " +
	"engineering_plan, what an engineering plan takes: the rolls and materials of each blueprint grade and experimental effect, " +
	"and for the whole plan each material's need, what the player holds and the shortfall; " +
	"material_trade, the cheapest material trader trade for more of one material from what the player holds, at the trader's rates, " +
	"leaving alone what an engineering plan needs;" + synthesisWords + " " +
	"missions, the player's missions, where each sends them and which expires first; " +
	"commander_ranks, the player's pilot ranks, the progress toward each next rank and their reputation with the superpowers; " +
	"unclaimed_vouchers, an estimate of the unclaimed bounties and combat bonds, by faction; " +
	"fines_and_bounties, the fines and bounties on the player as the journal recorded them, by faction or Power and system;" + tradeLogWords + " " +
	"stored_ships, the player's ships in storage and where each is; " +
	"stored_modules, the modules in storage and where, by name, class and rating; " +
	"powerplay_status, the Power the player is pledged to, their Powerplay rank and merits, the merits the next rank takes " +
	"and those of the current weekly cycle; " +
	"current_system_politics, the politics of the system the player is in: its Powerplay state, its Powers " +
	"and whether the player's Power controls it, and its factions with their influence, states and the player's reputation with each; " +
	"current_system_signals, the signals the game has listed in the system the player is in, such as conflict zones. " +
	"That state is read from the game's own journal files on this PC, and every answer says how old it is and what it could not find; " +
	"when it says how to refresh a value the question needs, tell the user. " +
	"A search starts from the system the user names; when none is named, it starts from the system the player is in, " +
	"read from those journal files, and the answer says so. " +
	rolePowerSentence +
	"The server only reads data and changes nothing in the game or on any website."

// stationMarketWords are the words of the instructions that name
// station_market, with the space before them, up to the semicolon that ends
// them. They come right after those of the commodity market search.
const stationMarketWords = " one named station's market and the goods it prohibits;"

// marketWords are the words of the instructions that name current_market,
// with the space before the tool's name, up to the semicolon that ends them.
// They come right after the clause of ship_cargo.
const marketWords = " current_market, prices, stock and demand at the last commodity market opened;"

// synthesisWords are the words of the instructions that name synthesis,
// with the space before the tool's name, up to the semicolon that ends them.
const synthesisWords = " synthesis, what the player can synthesise from the materials held, and how many times;"

// tradeLogWords are the words of the instructions that name trade_log, with
// the space before the tool's name, up to the semicolon that ends them. They
// come right after the clause of fines_and_bounties.
const tradeLogWords = " trade_log, the player's market purchases and sales, their profit, and smuggling prices;"

// rolePowerSentence is the sentence of the instructions on a search by
// Powerplay role that names no Power: it takes the pledged Power from the
// journal files the sentence before names.
const rolePowerSentence = "A search by Powerplay role takes the pledged Power from those files when no Power is named. "

// Options is what New needs.
type Options struct {
	Config config.Config
	Logger *slog.Logger     // nil discards
	Now    func() time.Time // the clock of the search domain, of row ages and of the player's state; nil means time.Now

	// Clock is for tests only: it is handed to the HTTP caller unchanged,
	// so an in-process test does not wait on pacing or on the retry delay,
	// and its Sleep is the wait of the journal reader, so a test does not
	// wait on a side file the game is rewriting. Nil means the real clock.
	// It is a Go value and never a flag or anything else a user can set:
	// the program always runs at the real pace.
	Clock upstream.Clock
}

// New returns a ready server. It makes no network call, reads no file and
// looks for no folder, so the server can answer its first request at once;
// the first request to Spansh happens inside the first search, and the first
// read of the journal folder inside the first state call.
//
// It builds, in order, the HTTP caller, the Spansh adapter on
// Config.SpanshURL and the search service, which writes out the
// abbreviations in a module's name by gamedata's rule; the journal reader on
// Config.JournalDir and the Tracker on that reader; then the search tools,
// which get the player's system from the Tracker for a search that names
// none and the pledged Power for a search by role that names none, and the
// state tools. The server
// reports the name and version from buildinfo, sends the server
// instructions, and advertises a tools capability with a static list (no
// list-changed notifications). Every request goes through toolkit.Protect.
func New(opts Options) (*mcp.Server, error) {
	logger := opts.Logger
	if logger == nil {
		logger = slog.New(slog.DiscardHandler)
	}

	caller := upstream.New(upstream.Options{
		UserAgent: buildinfo.Name + "/" + buildinfo.Version,
		Clock:     opts.Clock,
	})
	source := spansh.New(caller, opts.Config.SpanshURL)
	// The search never reads an abbreviation as a name: a module's name
	// such as FSD is refused, and gamedata's one table of abbreviations
	// only puts the name it writes out, Frame Shift Drive, first among the
	// closest names the refusal offers. search imports no gamedata, so it
	// is handed the function.
	service := search.NewService(source, opts.Now, search.WithModuleAbbreviations(gamedata.WriteOutAbbreviations))

	s := mcp.NewServer(
		&mcp.Implementation{Name: buildinfo.Name, Version: buildinfo.Version},
		&mcp.ServerOptions{
			Instructions: instructions,
			Logger:       logger,
			// A non-nil Tools capability stops the SDK from adding its
			// default, which announces list-changed notifications. The tool
			// list never changes while the server runs.
			Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
		},
	)
	toolkit.Protect(s, toolkit.Options{Logger: logger})

	now := opts.Now
	if now == nil {
		now = time.Now
	}
	var wait func(ctx context.Context, d time.Duration) error // nil: the reader waits on the real clock
	if opts.Clock != nil {
		wait = opts.Clock.Sleep
	}
	reader := journal.New(journal.Options{Dir: opts.Config.JournalDir, Wait: wait})
	tracker := commander.NewTracker(reader, now)
	if err := searchtools.Register(s, service, opts.Now, playerSystem(tracker), pledgedPower(tracker), config.JournalDirFlag); err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	if err := statetools.Register(s, tracker, config.JournalDirFlag); err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	return s, nil
}

// playerSystem returns the function that gives the search tools the system
// the player is in, from the Tracker's place. The search side and the state
// side meet only here: searchtools gets a plain function and knows nothing
// of the Tracker. Place returns a copy, so the Tracker's lock is released
// before the search goes to Spansh.
//
// A folder problem is NoJournalFolder; a place that is not known, for any
// reason, is NoLocation; any other error, the end of the call's time among
// them, is CouldNotBeRead. The view's read counts go to the call's log line,
// as a state call's do, and no journal value does.
func playerSystem(t *commander.Tracker) searchtools.PlayerSystem {
	return func(ctx context.Context) (searchtools.CurrentSystem, error) {
		v, err := t.Place(ctx)
		if err != nil {
			var fe *commander.FolderError
			if errors.As(err, &fe) {
				return searchtools.CurrentSystem{}, &searchtools.NoCurrentSystemError{Reason: searchtools.NoJournalFolder, Cause: err}
			}
			return searchtools.CurrentSystem{}, &searchtools.NoCurrentSystemError{Reason: searchtools.CouldNotBeRead, Cause: err}
		}
		statetools.CountReads(ctx, v.Counts)
		if v.Place.Known != commander.KnownYes {
			return searchtools.CurrentSystem{}, &searchtools.NoCurrentSystemError{Reason: searchtools.NoLocation}
		}
		return searchtools.CurrentSystem{Name: v.Place.System, SeenAt: v.Place.SeenAt}, nil
	}
}

// pledgedPower returns the function that gives the search tools the Power
// the player is pledged to, for a search by Powerplay role that names none,
// from the Tracker's pledge: the question powerplay_status asks, so the two
// tools cannot disagree. The search side and the state side meet only here:
// searchtools gets a plain function and knows nothing of the Tracker. Pledge
// returns a copy, so the Tracker's lock is released before the search goes
// to Spansh.
//
// A pledge that is known, pledged and with a Power a line named gives that
// Power as the game names it, with the time of the last line about the
// pledge. A folder problem is NoPledgeJournalFolder; a commander who is not
// pledged, whether a line says they left or no line says anything, is
// NotPledged; a pledge that is not known, or one whose Power no line named,
// is PledgedPowerNotKnown; any other error, the end of the call's time among
// them, is PledgeCouldNotBeRead. The view's read counts go to the call's log
// line, as a state call's do, and no journal value does.
func pledgedPower(t *commander.Tracker) searchtools.PlayerPledge {
	return func(ctx context.Context) (searchtools.PledgedPower, error) {
		v, err := t.Pledge(ctx)
		if err != nil {
			var fe *commander.FolderError
			if errors.As(err, &fe) {
				return searchtools.PledgedPower{}, &searchtools.NoPledgedPowerError{Reason: searchtools.NoPledgeJournalFolder, Cause: err}
			}
			return searchtools.PledgedPower{}, &searchtools.NoPledgedPowerError{Reason: searchtools.PledgeCouldNotBeRead, Cause: err}
		}
		statetools.CountReads(ctx, v.Counts)
		pl := v.Pledge
		switch {
		case pl.Known != commander.KnownYes:
			return searchtools.PledgedPower{}, &searchtools.NoPledgedPowerError{Reason: searchtools.PledgedPowerNotKnown}
		case !pl.Pledged:
			return searchtools.PledgedPower{}, &searchtools.NoPledgedPowerError{Reason: searchtools.NotPledged}
		case !pl.Power.Given:
			return searchtools.PledgedPower{}, &searchtools.NoPledgedPowerError{Reason: searchtools.PledgedPowerNotKnown}
		}
		return searchtools.PledgedPower{Name: pl.Power.Value, AsOf: pl.At}, nil
	}
}
