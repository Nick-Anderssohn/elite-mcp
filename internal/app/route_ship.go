package app

import (
	"context"
	"errors"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
)

// This file hands plan_route what it needs of the state side and of the game's
// tables: the player's ship, as search takes it, and a drive by its name. The
// two sides meet only here. Nothing is decided here but which value of the one
// side means which of the other.

// playerShip returns the function that gives the search tools a ship of the
// player's, from Tracker.JumpShip: the ship flown, or the one an id names.
// JumpShip returns a copy, so the Tracker's lock is released before a route is
// asked of Spansh.
//
// A folder problem is NoShipJournalFolder; any other error, the end of the
// call's time among them, is ShipCouldNotBeRead. A ship that is not the
// player's, or cannot be told, is no error: its standing says so. The view's
// read counts go to the call's log line, as a state call's do, and no journal
// value does.
func playerShip(t *commander.Tracker) searchtools.PlayerShip {
	return func(ctx context.Context, id *uint64) (search.PlayerShip, error) {
		var asked commander.Opt[commander.ShipID]
		if id != nil {
			asked = commander.Some(commander.ShipID(*id))
		}
		v, err := t.JumpShip(ctx, asked)
		if err != nil {
			reason := searchtools.ShipCouldNotBeRead
			var fe *commander.FolderError
			if errors.As(err, &fe) {
				reason = searchtools.NoShipJournalFolder
			}
			return search.PlayerShip{}, &searchtools.NoPlayerShipError{Reason: reason, Cause: err}
		}
		statetools.CountReads(ctx, v.Counts)
		return shipForRoute(v), nil
	}
}

// shipStandings says which standing of search each of commander's cases of a
// ship is.
var shipStandings = map[commander.WhoseShip]search.ShipStanding{
	commander.TheShipFlown:      search.ShipFlown,
	commander.ShipInStorage:     search.ShipStored,
	commander.NotThePlayersShip: search.ShipNotThePlayers,
	commander.ShipCannotBeTold:  search.ShipCannotBeTold,
}

// figureReasons says which reason of search each of commander's reasons is.
var figureReasons = map[commander.JumpReason]search.FigureReason{
	commander.JumpNoLoadout:           search.ReasonNoLoadout,
	commander.JumpNoLoadoutInLookBack: search.ReasonNoLoadoutInLookBack,
	commander.JumpNotWrittenYet:       search.ReasonNotWrittenYet,
	commander.JumpChangedSinceLoadout: search.ReasonChangedSinceLoadout,
	commander.JumpNotGivenByLoadout:   search.ReasonNotGivenByLoadout,
	commander.JumpNotInTable:          search.ReasonNotInTable,
	commander.JumpShipNotFlown:        search.ReasonShipNotFlown,
}

// shipForRoute maps commander's view of a ship to search's, figure by figure.
// The ship's name and ident have no place in the latter, and stay behind.
func shipForRoute(v commander.JumpShipView) search.PlayerShip {
	f := v.Figures
	s := search.PlayerShip{
		Standing:         shipStandings[v.Whose],
		LoadoutAsOf:      f.AsOf,
		ModulesChangedAt: f.ModulesChangedAt,
		UnladenMass:      routeFigure(f.UnladenMass),
		MainTank:         routeFigure(f.MainTank),
		OptimalMass:      routeFigure(f.OptimalMass),
		MaxFuelPerJump:   routeFigure(f.MaxFuelPerJump),
		MaxFuelFromTable: f.MaxFuelFromTable,
		BoosterBonus:     routeFigure(f.BoosterBonus),
	}
	if v.Ship.Known == commander.KnownYes {
		s.TypeName = v.Ship.TypeName
		if v.Ship.ID.Given {
			s.ID = new(uint64(v.Ship.ID.Value))
		}
	}
	if f.Drive.Row.Given {
		s.Drive.Drive = new(routeDrive(f.Drive.Row.Value))
	} else {
		s.Drive.Reason = figureReasons[f.Drive.Reason]
	}
	if v.Hold.Tonnes.Given {
		s.Hold = search.PlayerHold{Tonnes: new(v.Hold.Tonnes.Value), AsOf: v.Hold.AsOf}
	} else {
		s.Hold.Reason = figureReasons[v.Hold.Reason]
	}
	if f.FuelScoop.Given {
		s.FuelScoop = new(f.FuelScoop.Value)
	}
	return s
}

// routeFigure maps one figure, known or not known with its reason.
func routeFigure(f commander.JumpFigure) search.PlayerFigure {
	if !f.Value.Given {
		return search.PlayerFigure{Reason: figureReasons[f.Reason]}
	}
	return search.PlayerFigure{Value: new(f.Value.Value)}
}

// routeDrive maps a row of gamedata's drive table to search's drive.
func routeDrive(d gamedata.FrameShiftDrive) search.Drive {
	return search.Drive{
		Name:             d.Name,
		FuelPower:        d.FuelPower,
		FuelMultiplier:   d.FuelMultiplier,
		MaxFuelPerJump:   d.MaxFuelPerJump,
		MaxFuelOneSource: d.MaxFuelOneSource != "",
		NeutronFactor:    d.NeutronFactor,
	}
}

// driveByName finds a drive of gamedata's table by a typed name. For a name
// that fits none it offers the closest ones, or, when none is close, every
// drive of the table.
func driveByName(name string) (search.Drive, bool, []string) {
	d, ok, offer := gamedata.FindFrameShiftDrive(name)
	if ok {
		return routeDrive(d), true, nil
	}
	if len(offer) == 0 {
		offer = gamedata.FrameShiftDriveNames()
	}
	return search.Drive{}, false, offer
}
