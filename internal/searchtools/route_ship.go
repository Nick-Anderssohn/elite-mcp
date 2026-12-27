package searchtools

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds where plan_route gets what the call does not type: the
// player's ship and the figures of a drive named. Both come from plain
// functions the server hands Register, as the player's system does (start.go):
// this package knows nothing of the journal or of the game's tables. Which
// figures a route needs, and which source of a figure wins, are the domain's
// rules (search, "The ship of a route").

// PlayerShip returns a ship of the player's: the one they fly for a nil id, and
// otherwise the one the id names, whose Standing says whether it is theirs. An
// error is a *NoPlayerShipError.
type PlayerShip func(ctx context.Context, id *uint64) (search.PlayerShip, error)

// DriveByName finds the frame shift drive a typed name means. For a name that
// fits none, ok is false and offer holds the names to offer.
type DriveByName func(name string) (drive search.Drive, ok bool, offer []string)

// NoPlayerShip is why the player's ship cannot be given.
type NoPlayerShip int

// The reasons the player's ship cannot be given.
const (
	// NoShipJournalFolder is a journal folder the server cannot use: missing,
	// empty, unreadable or not a journal folder.
	NoShipJournalFolder NoPlayerShip = iota + 1
	// ShipCouldNotBeRead is any other failure to read the ship, the end of the
	// call's time among them.
	ShipCouldNotBeRead
)

// String returns the reason's name, for the log and test failures.
func (r NoPlayerShip) String() string {
	switch r {
	case NoShipJournalFolder:
		return "no journal folder"
	case ShipCouldNotBeRead:
		return "could not be read"
	}
	return fmt.Sprintf("NoPlayerShip(%d)", int(r))
}

// NoPlayerShipError says the player's ship cannot be given, and why.
type NoPlayerShipError struct {
	Reason NoPlayerShip
	Cause  error // for the log; never shown, and never a value of the journal
}

// Error names the reason, and the cause when there is one. It is the text
// the log gets; the model reads the text of the reason instead.
func (e *NoPlayerShipError) Error() string {
	msg := "the player's ship cannot be given: " + e.Reason.String()
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

// Unwrap returns Cause.
func (e *NoPlayerShipError) Unwrap() error { return e.Cause }

// routeShips is what plan_route needs to know of ships and drives.
type routeShips struct {
	player PlayerShip  // nil: the server cannot give the player's ship
	drive  DriveByName // nil: the server knows no drive
	flag   string      // the journal folder flag, with its two dashes
}

// named returns the drive a call names, or nil when it names none. A name that
// fits no drive is refused with the names to offer.
func (r routeShips) named(name string) (*search.Drive, error) {
	if strings.TrimSpace(name) == "" {
		return nil, nil
	}
	var offer []string
	if r.drive != nil {
		drive, ok, names := r.drive(name)
		if ok {
			return &drive, nil
		}
		offer = names
	}
	return nil, toolkit.UserError(unknownDriveText(name, offer))
}

// of returns the player's ship for q, or nil when q needs none: the domain says
// whether it does. q has been checked, so the domain refuses nothing here. When
// the ship cannot be read, the error is the one the model reads.
func (r routeShips) of(ctx context.Context, q search.RouteQuery, id *uint64) (*search.PlayerShip, error) {
	needed, err := search.NeedsPlayerShip(q.Figures, q.Drive, id != nil)
	if err != nil {
		return nil, routeToolError(err, start{}, nil)
	}
	if !needed {
		return nil, nil
	}
	if r.player == nil {
		return nil, toolkit.UserError(noShipText(noPlayerShipWhy, missingWithoutShip(q), id != nil))
	}
	ship, err := r.player(ctx, id)
	if err != nil {
		var ns *NoPlayerShipError
		if !errors.As(err, &ns) {
			// An error this package does not know can quote anything, the
			// ship's id among it, so the log gets its kind alone.
			ns = &NoPlayerShipError{Reason: ShipCouldNotBeRead, Cause: fmt.Errorf("an unexpected error (%T)", err)}
		}
		return nil, toolkit.UserErrorWithCause(noShipText(r.why(ns.Reason), missingWithoutShip(q), id != nil), ns)
	}
	return &ship, nil
}

// missingWithoutShip returns what the call would have to give for a route with
// no ship of the player's: nothing when it gives every figure and named a ship
// all the same.
func missingWithoutShip(q search.RouteQuery) []search.ShipFault {
	_, err := search.CompleteRouteShip(q.Figures, q.Drive, nil)
	var incomplete *search.RouteShipError
	if !errors.As(err, &incomplete) || incomplete.Faults[0].Kind != search.ShipFaultMissing {
		return nil
	}
	return incomplete.Faults
}

// noPlayerShipWhy is why a server that was given no way to read the player's
// ship cannot give it.
const noPlayerShipWhy = "this server was started with no way to read the player's ship."

// why says why the player's ship cannot be given. The text of a folder problem
// names the flag and never a path, and serves every problem the folder can
// have, so it does not say the folder was not found.
func (r routeShips) why(reason NoPlayerShip) string {
	if reason == NoShipJournalFolder {
		return "the server could not use a journal folder to read the player's ship from. " +
			"The journal folder is set with " + r.flag + " when the server starts."
	}
	return "the player's ship could not be read just now."
}
