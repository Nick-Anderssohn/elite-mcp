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
// come first. It is an overview, by area, of the kinds of question the
// server answers: the searches by area, then the player's state by area.
// It names no tool, since a model sees every tool's name and description
// before it loads any, and a tool a later change adds is covered by an
// area, not by a clause of its own. It keeps the rules a model needs before
// it calls a tool: that a search near a system can be sorted by other fields
// than distance or price, sortedSearchesSentence; where search data comes from
// and how old it can be;
// where the player's state is read from and that every answer says how old
// it is and what it could not find; to tell the user what a state answer
// says refreshes a value the question needs; where a search starts, from
// the system the user names, or else from the system the player is in; where
// a search by Powerplay role takes its Power from when none is named,
// rolePowerSentence; and that the server only reads. The tests named
// TestInstructions... hold it, TestInstructionsAreAnOverviewByArea among
// them, which holds each area's words, that no tool is named, and its length
// to at most maxOverviewChars.
const instructions = "Elite Dangerous search and player-state server: it finds stations, commodity markets, shipyards and outfitting, " +
	"bodies, stars and star systems near a star system, and reports the player's own state in the game. " +
	"The searches: stations, such as the nearest one with a given service, material trader, technology broker, large landing pad, " +
	"government or prohibited commodity; " +
	"commodity markets to buy or sell at, and one named station's market and the goods it prohibits; " +
	"stations whose shipyard or outfitting sells given ships and modules; " +
	"planets, moons and stars by raw material, surface signal, ring hotspot or kind of body; " +
	"stars by kind, such as neutron stars or stars to scoop fuel from, and the main star a ship arrives at; " +
	"star systems by faction state, minor faction, allegiance, security level or Powerplay, and every minor faction of one system; " +
	"the straight-line distance between two systems and the least number of jumps at a jump range; " +
	"and a real route between two systems, jump by jump, with or without neutron star boosts, for the player's ship or another. " +
	sortedSearchesSentence +
	"Search data comes from Spansh (spansh.co.uk) and is reported by players, " +
	"so it can be hours or days old: every row says when it was updated, and an answer should say how old its data is. " +
	"The player's state: where they are, their ship, credits and legal state; " +
	"the ship's loadout, engineering, jump range and power; the plotted route; " +
	"materials, cargo and the last commodity market opened; " +
	"the engineers, what an engineering plan takes, material trader trades and synthesis; missions; " +
	"pilot ranks and reputation, with the superpowers and with any minor faction met; the game's lifetime career statistics; " +
	"an estimate of unclaimed bounties and combat bonds, and the fines and bounties on the player; " +
	"market purchases and sales with their profit and smuggling prices; ships and modules in storage; " +
	"the Powerplay pledge, rank and merits; the politics and signals of the system the player is in; " +
	"and exobiology: the bodies sampled and mapped, the genera found, each species' progress, what was sold, " +
	"and the base value of the analysed data not yet sold. " +
	"That state is read from the game's own journal files on this PC, and every answer says how old it is and what it could not find; " +
	"when it says how to refresh a value the question needs, tell the user. " +
	"A search starts from the system the user names; when none is named, it starts from the system the player is in, " +
	"read from those journal files, and the answer says so. " +
	rolePowerSentence +
	"The server only reads data and changes nothing in the game or on any website."

// sortedSearchesSentence is the sentence of the instructions on the order of
// the rows of the six searches near a system: the one they have when a call
// names none, and that it can be another.
const sortedSearchesSentence = "A search near a system, for stations, commodity markets, bodies, stars or systems, " +
	"lists the nearest first, or a commodity's best price, and can be sorted by many other fields instead, " +
	"highest or lowest first, such as the most visited stations, the hottest stars or the most populous systems. "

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
	// and its Sleep is the wait of the journal reader and of a call for a
	// route, so a test does not wait on a side file the game is rewriting or
	// on a plot. Nil means the real clock.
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
// none, the pledged Power for a search by role that names none and the
// player's ship for a route, and a drive by its name from gamedata; and the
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
		UserAgent: buildinfo.UserAgent(),
		Clock:     opts.Clock,
	})
	source := spansh.New(caller, opts.Config.SpanshURL)
	var wait func(ctx context.Context, d time.Duration) error // nil: the service and the reader wait on the real clock
	if opts.Clock != nil {
		wait = opts.Clock.Sleep
	}
	// The search never reads an abbreviation as a name: a module's name
	// such as FSD is refused, and gamedata's one table of abbreviations
	// only puts the name it writes out, Frame Shift Drive, first among the
	// closest names the refusal offers. search imports no gamedata, so it
	// is handed the function.
	service := search.NewService(source, opts.Now,
		search.WithModuleAbbreviations(gamedata.WriteOutAbbreviations), search.WithWait(wait))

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
	reader := journal.New(journal.Options{Dir: opts.Config.JournalDir, Wait: wait})
	tracker := commander.NewTracker(reader, now)
	if err := searchtools.Register(s, service, opts.Now, journalOf(tracker), driveByName); err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	if err := statetools.Register(s, tracker, config.JournalDirFlag); err != nil {
		return nil, fmt.Errorf("app: %w", err)
	}
	return s, nil
}

// journalOf returns what the search tools may ask of the player's journal,
// each question answered by t.
func journalOf(t *commander.Tracker) searchtools.Journal {
	return searchtools.Journal{
		System:  playerSystem(t),
		Pledge:  pledgedPower(t),
		Ship:    playerShip(t),
		DirFlag: config.JournalDirFlag,
	}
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
