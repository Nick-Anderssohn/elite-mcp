// Package statetools is the edge between the player's state and the model:
// the tools that answer from the game's journal files on this PC.
//
// Each tool asks a Tracker one question, and turns the view or the error into
// what the model reads. What every state tool shares is built here once: the
// envelope of an answer (the time of the newest journal line read, the game's
// state, what is not known and why, the warnings), the texts of folder errors, of a call out of time
// and of each kind of warning, and the counts each call adds to its log line.
//
// Only fields of a tool's output type reach the model. No raw journal line,
// no account id and no folder path is ever part of an answer: the views hold
// none of the first two, and the path of a folder error goes to the log
// alone, through the error's cause.
//
// It imports no adapter: it reaches the journal files only through the
// Tracker.
package statetools

import (
	"context"
	"errors"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Tracker is what the tools need from the player's state.
// *commander.Tracker satisfies it.
//
// Later cycles add one method for each question they add.
type Tracker interface {
	Status(ctx context.Context) (commander.StatusView, error)
	Loadout(ctx context.Context) (commander.LoadoutView, error)
	LoadoutOfShip(ctx context.Context, id commander.ShipID) (commander.LoadoutView, error)
	Route(ctx context.Context) (commander.RouteView, error)
	Materials(ctx context.Context) (commander.MaterialsView, error)
	Cargo(ctx context.Context) (commander.CargoView, error)
	Engineers(ctx context.Context) (commander.EngineersView, error)
	EngineeringInputs(ctx context.Context) (commander.EngineeringInputsView, error)
	EngineeringInputsOfShip(ctx context.Context, id commander.ShipID) (commander.EngineeringInputsView, error)
	Ranks(ctx context.Context) (commander.RanksView, error)
	Missions(ctx context.Context) (commander.MissionsView, error)
	Vouchers(ctx context.Context) (commander.VouchersView, error)
	FinesAndBounties(ctx context.Context) (commander.FinesAndBountiesView, error)
	StoredShips(ctx context.Context) (commander.StoredShipsView, error)
	StoredModules(ctx context.Context) (commander.StoredModulesView, error)
	Pledge(ctx context.Context) (commander.PledgeView, error)
	Politics(ctx context.Context) (commander.PoliticsView, error)
	Signals(ctx context.Context) (commander.SignalsView, error)
}

// Register adds the state tools to s. journalDirFlag is the name of the
// flag that points the server at a journal folder, without its dashes, as
// the config package exports it; the texts of folder errors show it with
// the two dashes in front.
func Register(s *mcp.Server, t Tracker, journalDirFlag string) error {
	if s == nil {
		return errors.New("statetools: no server")
	}
	if t == nil {
		return errors.New("statetools: no tracker")
	}
	if journalDirFlag == "" {
		return errors.New("statetools: no name for the journal folder flag")
	}
	e := errorTexts{flag: "--" + journalDirFlag}
	for _, add := range []func(*mcp.Server, Tracker, errorTexts) error{
		addCommanderStatus,
		addShipLoadout,
		addPlottedRoute,
		addMaterials,
		addShipCargo,
		addEngineers,
		addEngineeringPlan,
		addMaterialTrade,
		addSynthesis,
		addCommanderRanks,
		addMissions,
		addUnclaimedVouchers,
		addFinesAndBounties,
		addStoredShips,
		addStoredModules,
		addPowerplayStatus,
		addCurrentSystemPolitics,
		addCurrentSystemSignals,
	} {
		if err := add(s, t, e); err != nil {
			return err
		}
	}
	return nil
}
