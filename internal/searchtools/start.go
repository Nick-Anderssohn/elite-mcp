package searchtools

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds where a search starts: the system the call names, or,
// when it names none, the system the player is in. The player's system comes
// from a plain function the server hands Register; this package knows
// nothing of the journal or of the state tools. It also holds what an answer
// says when it started from the player's system, the texts of a search that
// has no system to start from, and what the log may hold of such a search.

// CurrentSystem is the system the player is in, as the server last read it.
type CurrentSystem struct {
	Name   string
	SeenAt time.Time // when the game's journal last placed the player there
}

// NoCurrentSystem is why the player's system cannot be given.
type NoCurrentSystem int

// The reasons the player's system cannot be given.
const (
	// NoJournalFolder is a journal folder the server cannot use: missing,
	// empty, unreadable or not a journal folder.
	NoJournalFolder NoCurrentSystem = iota + 1
	// NoLocation is journal files that do not say where the player is.
	NoLocation
	// CouldNotBeRead is any other failure to read the player's position,
	// the end of the call's time among them.
	CouldNotBeRead
)

// String returns the reason's name, for the log and test failures.
func (r NoCurrentSystem) String() string {
	switch r {
	case NoJournalFolder:
		return "no journal folder"
	case NoLocation:
		return "no location in the journal files"
	case CouldNotBeRead:
		return "could not be read"
	}
	return fmt.Sprintf("NoCurrentSystem(%d)", int(r))
}

// NoCurrentSystemError says the player's system cannot be given, and why.
type NoCurrentSystemError struct {
	Reason NoCurrentSystem
	Cause  error // for the log; never shown
}

// Error names the reason, and the cause when there is one. It is the text
// the log gets; the model reads the text of the reason instead.
func (e *NoCurrentSystemError) Error() string {
	msg := "the player's system cannot be given: " + e.Reason.String()
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

// Unwrap returns Cause.
func (e *NoCurrentSystemError) Unwrap() error { return e.Cause }

// PlayerSystem returns the system the player is in, or a
// *NoCurrentSystemError.
type PlayerSystem func(ctx context.Context) (CurrentSystem, error)

// starts is what every tool needs to know where a search starts.
type starts struct {
	player PlayerSystem // nil: the server cannot give the player's system
	pledge PlayerPledge // nil: the server cannot give the pledged Power
	flag   string       // the journal folder flag, with its two dashes
}

// startArg names the argument a search starts from: its property, as the
// model reads it, and the query field a domain error names it by.
type startArg struct {
	prop  string
	field string
}

// The arguments a search, a distance and the factions of one system start
// from.
var (
	referenceArg = startArg{prop: "reference_system", field: "ReferenceSystem"}
	fromArg      = startArg{prop: "from_system", field: "From"}
	systemArg    = startArg{prop: "system", field: "System"}
)

// start is where one search started.
type start struct {
	arg        startArg
	fromPlayer bool          // the call named no system
	player     CurrentSystem // the player's system, when fromPlayer
}

// resolve returns the system a search starts from, and where it came from.
// A name with text in it once trimmed, as search trims a name, is returned
// as the call gave it, and the player's system is never asked for. Otherwise
// it is the player's system; when that cannot be given, the error is the one
// the model reads.
func (st starts) resolve(ctx context.Context, named string, arg startArg) (string, start, error) {
	if strings.TrimSpace(named) != "" {
		return named, start{arg: arg}, nil
	}
	if st.player == nil {
		return "", start{}, toolkit.UserError(noSystemText(arg, noPlayerSystemWhy))
	}
	cur, err := st.player(ctx)
	if err == nil && strings.TrimSpace(cur.Name) == "" {
		err = &NoCurrentSystemError{Reason: NoLocation}
	}
	if err != nil {
		var nc *NoCurrentSystemError
		if !errors.As(err, &nc) {
			nc = &NoCurrentSystemError{Reason: CouldNotBeRead, Cause: err}
		}
		return "", start{}, toolkit.UserErrorWithCause(noSystemText(arg, st.why(nc.Reason)), nc)
	}
	return cur.Name, start{arg: arg, fromPlayer: true, player: cur}, nil
}

// standIn stands in, while a call's arguments are checked before any journal
// file is read, for a name the journal files would give: the player's
// system, or the Power the player is pledged to. The domain names the value
// of such a name only to say that it is missing, which a stand-in never is,
// so no text the model reads and no log line can hold it.
const standIn = "stand-in"

// orStandIn returns named, or the stand-in when named has no text in it once
// trimmed, which is when resolve and resolveRolePower ask the journal. A tool
// builds with it the query it gives checkedStart.
func orStandIn(named string) string {
	if strings.TrimSpace(named) == "" {
		return standIn
	}
	return named
}

// checkedStart returns the system a search starts from, as resolve does,
// after checking the call's own arguments by the domain's rules. unread is
// the call's query with a stand-in for each name the journal files would
// give, and props names its fields as the arguments. A call the domain
// refuses is answered with the refusal, in the domain's words as toolError
// gives them, and reads no journal file. The rule stays the domain's: this
// runs Normalize, which the search runs again on the query it is given.
//
// Every search with a query starts through here, so none can read a journal
// file before its arguments are checked. plan_route, which reads the player's
// ship between the two steps, takes them itself (newRoute).
func checkedStart[Q interface{ Normalize() (Q, error) }](ctx context.Context, st starts, unread Q, props map[string]string, named string, arg startArg) (string, start, error) {
	if _, err := unread.Normalize(); err != nil {
		return "", start{}, toolError(err, props)
	}
	return st.resolve(ctx, named, arg)
}

// noPlayerSystemWhy is why a server that was given no way to read the
// player's position cannot give the player's system.
const noPlayerSystemWhy = "this server was started with no way to read the player's position."

// why says why the player's system cannot be given. The text of a folder
// problem names the flag and never a path, and serves every problem the
// folder can have, so it does not say the folder was not found.
func (st starts) why(r NoCurrentSystem) string {
	switch r {
	case NoJournalFolder:
		return "the server could not use a journal folder to read the player's position from. " +
			"The journal folder is set with " + st.flag + " when the server starts."
	case NoLocation:
		return "the game's journal files do not say where the player is."
	default:
		return "the player's position could not be read just now."
	}
}

// noSystemText is the text the model reads for a search that named no
// system when the player's system cannot be given: no system was named, why
// the server cannot supply one, and what to do.
func noSystemText(arg startArg, why string) string {
	return fmt.Sprintf("No %s was named, and the server cannot supply the system the player is in: %s "+
		"Ask the user which system to start from, and call again with it as %s.", arg.prop, why, arg.prop)
}

// toolError turns an error of the search, or of the mapping of its answer,
// into the error the model reads, and decides what the log gets, for a
// search that read nothing from the journal but, perhaps, the player's
// system. A search from a named system is worded and logged as it always
// was; one from the player's system as journalToolError says.
func (s start) toolError(err error, props map[string]string) error {
	return s.journalToolError(err, props, false)
}

// journalToolError is toolError for a search whose role's Power came from
// the journal when pledged is true. A search that read nothing from the
// journal, from a named system and with no Power from the journal, is
// worded and logged as it always was. Any other logs no text that can carry
// what was read, the system's name or the Power's, whichever was read: a
// system Spansh does not know is worded as the player's when the search
// started from the player's system; a value missing from Spansh's list is
// worded as for a named search, and logs its list and its string, which are
// of the adapter's mapping, and not its detail; an order's field missing from
// Spansh's list of sortable fields likewise; any other contract breach
// logs its kind and not its detail; and an error the tools would pass on
// unchanged is replaced by one that names its kind only. This one rule
// serves both ways into such a search, so neither can log what the other
// keeps out.
func (s start) journalToolError(err error, props map[string]string, pledged bool) error {
	if !s.fromPlayer && !pledged {
		return toolError(err, props)
	}
	on, quotes := journalReadWords(s.fromPlayer, pledged)
	var (
		unknown  *search.UnknownSystemError
		missing  *search.SourceValueMissingError
		unsorted *search.SourceOrderMissingError
		contract *search.SourceContractError
	)
	switch {
	case s.fromPlayer && errors.As(err, &unknown) && unknown.Field == s.arg.field:
		return toolkit.UserError(unknownPlayerSystemText(unknown, s.arg))
	case errors.As(err, &missing):
		// The list and the string are of the adapter's own mapping, and
		// cannot carry what was read; the detail is the adapter's prose,
		// and is left out as any contract breach's is.
		return toolkit.UserErrorWithCause(valueMissingText(missing), fmt.Errorf(
			"%s's %s list no longer holds %q, which the search maps a value to, %s; "+
				"the detail is left out", missing.Source, missing.List, missing.Missing, on))
	case errors.As(err, &unsorted):
		// The list and the field are of the adapter's own mapping too.
		return toolkit.UserErrorWithCause(orderMissingText(unsorted), fmt.Errorf(
			"%s's %s list no longer holds %q, which the search was to be sorted by, %s; "+
				"the detail is left out", unsorted.Source, unsorted.List, unsorted.Field, on))
	case errors.As(err, &contract):
		return toolkit.UserErrorWithCause(contractText, fmt.Errorf(
			"the source's answer broke its contract, %s; "+
				"the detail is left out, as it can quote %s", on, quotes))
	}
	if out, ok := domainError(err, props); ok {
		return out
	}
	return fmt.Errorf("an unexpected error (%T), %s; "+
		"the detail is left out, as it can name %s", err, on, quotes)
}

// journalReadWords returns, for the log of a search that read the player's
// system, the pledged Power or both from the journal, the words that say
// which search it was and what its detail could quote.
func journalReadWords(system, pledge bool) (on, quotes string) {
	switch {
	case system && pledge:
		return "on a search from the player's system by the Power the player is pledged to", "the system or the Power"
	case pledge:
		return "on a search by the Power the player is pledged to", "the Power"
	}
	return "on a search from the player's system", "the system"
}

// unknownPlayerSystemText is the text the model reads when the source knows
// no system of the player's system's name. The model typed no name, so it
// blames no argument: it says where the name came from and asks for a
// system to be named.
func unknownPlayerSystemText(e *search.UnknownSystemError, arg startArg) string {
	msg := fmt.Sprintf("No %s was named, so the search started from %q, the player's current system as read from the game's journal; "+
		"%s knows no system of that name.", arg.prop, e.Name, sourceName)
	if len(e.Candidates) > 0 {
		names := e.Candidates[:min(len(e.Candidates), search.MaxSuggestions)]
		quoted := make([]string, len(names))
		for i, n := range names {
			quoted[i] = fmt.Sprintf("%q", n)
		}
		msg += " " + sourceName + " offered these names instead: " + strings.Join(quoted, ", ") + "."
	}
	return msg + fmt.Sprintf(" Ask the user which system to start from, and call again with it as %s.", arg.prop)
}

// locationAge is how old the player's position is, in an answer that
// started from the player's system.
type locationAge struct {
	PlayerLocationSeenAt     string `json:"player_location_seen_at,omitempty" jsonschema:"When the game's journal last placed the player in that system, in UTC (RFC 3339). Present only when the system was not named."`
	PlayerLocationAgeSeconds *int64 `json:"player_location_age_seconds,omitempty" jsonschema:"Whole seconds since player_location_seen_at. Present only when the system was not named."`
}

// playerLocation is what a search's answer says when it started from the
// player's system. Every field is absent when the call named its system, so
// such an answer is what it always was.
type playerLocation struct {
	ReferenceIsPlayerLocation bool `json:"reference_is_player_location,omitempty" jsonschema:"True when reference_system was not named in the call: it is the system the game's journal last placed the player in. Absent when it was named."`
	locationAge
}

// fromPlayerLocation is system_distance's counterpart of playerLocation.
type fromPlayerLocation struct {
	FromIsPlayerLocation bool `json:"from_is_player_location,omitempty" jsonschema:"True when from_system was not named in the call: it is the system the game's journal last placed the player in. Absent when it was named."`
	locationAge
}

// systemPlayerLocation is system_factions' counterpart of playerLocation.
type systemPlayerLocation struct {
	SystemIsPlayerLocation bool `json:"system_is_player_location,omitempty" jsonschema:"True when system was not named in the call: it is the system the game's journal last placed the player in. Absent when it was named."`
	locationAge
}

// age returns how old the player's position is at now, never below zero.
func (s start) age(now time.Time) locationAge {
	secs := max(0, int64(now.Sub(s.player.SeenAt)/time.Second))
	return locationAge{PlayerLocationSeenAt: timestamp(s.player.SeenAt), PlayerLocationAgeSeconds: &secs}
}

// reference returns what a search's answer says of where it started at now.
func (s start) reference(now time.Time) playerLocation {
	if !s.fromPlayer {
		return playerLocation{}
	}
	return playerLocation{ReferenceIsPlayerLocation: true, locationAge: s.age(now)}
}

// from returns what a distance's answer says of where it started at now.
func (s start) from(now time.Time) fromPlayerLocation {
	if !s.fromPlayer {
		return fromPlayerLocation{}
	}
	return fromPlayerLocation{FromIsPlayerLocation: true, locationAge: s.age(now)}
}

// system returns what the answer of system_factions says of where it
// started at now.
func (s start) system(now time.Time) systemPlayerLocation {
	if !s.fromPlayer {
		return systemPlayerLocation{}
	}
	return systemPlayerLocation{SystemIsPlayerLocation: true, locationAge: s.age(now)}
}
