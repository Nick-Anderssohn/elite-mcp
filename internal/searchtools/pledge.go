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

// This file holds the Power a search by Powerplay role is for when the call
// names none: the Power the player is pledged to. It comes from a plain
// function the server hands Register, as the player's system does
// (start.go); this package knows nothing of the journal or of the state
// tools. The function is called only for a call that asks for a role and
// names no Power. The file also holds what an answer says when its Power came
// from the journal, the texts of a role search that has no Power to search
// for, and the text of a Power from the journal that the source does not
// list.

// PledgedPower is the Power the player is pledged to, as the server last
// read it.
type PledgedPower struct {
	Name string    // as the game names it
	AsOf time.Time // the time of the game's journal's last line about the pledge
}

// NoPledgedPower is why the Power the player is pledged to cannot be given.
type NoPledgedPower int

// The reasons the pledged Power cannot be given.
const (
	// NoPledgeJournalFolder is a journal folder the server cannot use:
	// missing, empty, unreadable or not a journal folder.
	NoPledgeJournalFolder NoPledgedPower = iota + 1
	// NotPledged is journal files that do not show the player pledged to a
	// Power: a line says they left, or no line says anything of a pledge.
	NotPledged
	// PledgedPowerNotKnown is journal files that do not say which Power the
	// player is pledged to: the pledge is not known, or no line named its
	// Power.
	PledgedPowerNotKnown
	// PledgeCouldNotBeRead is any other failure to read the pledge, the end
	// of the call's time among them.
	PledgeCouldNotBeRead
)

// String returns the reason's name, for the log and test failures.
func (r NoPledgedPower) String() string {
	switch r {
	case NoPledgeJournalFolder:
		return "no journal folder"
	case NotPledged:
		return "not pledged in the journal files"
	case PledgedPowerNotKnown:
		return "no Power named in the journal files"
	case PledgeCouldNotBeRead:
		return "could not be read"
	}
	return fmt.Sprintf("NoPledgedPower(%d)", int(r))
}

// NoPledgedPowerError says the pledged Power cannot be given, and why.
type NoPledgedPowerError struct {
	Reason NoPledgedPower
	Cause  error // for the log; never shown
}

// Error names the reason, and the cause when there is one. It is the text
// the log gets; the model reads the text of the reason instead. It never
// holds a Power's name: no reason has one, and the cause is the journal
// side's error, whose text names no value of the journal.
func (e *NoPledgedPowerError) Error() string {
	msg := "the player's pledged Power cannot be given: " + e.Reason.String()
	if e.Cause != nil {
		msg += ": " + e.Cause.Error()
	}
	return msg
}

// Unwrap returns Cause.
func (e *NoPledgedPowerError) Unwrap() error { return e.Cause }

// PlayerPledge returns the Power the player is pledged to, or a
// *NoPledgedPowerError.
type PlayerPledge func(ctx context.Context) (PledgedPower, error)

// rolePowerArg is the argument that names the Power of a role.
const rolePowerArg = "role_power"

// roleSource is where the Power of one search's role came from.
type roleSource struct {
	fromPledge bool         // the call asked for a role and named no Power
	pledge     PledgedPower // the pledged Power, when fromPledge
}

// resolveRolePower returns the Power a search's role is for, and where it
// came from. With no role, or with a named Power that has text in it once
// trimmed, as search trims it, named is returned as the call gave it and the
// pledged Power is never asked for. Otherwise it is the pledged Power; when
// that cannot be given, the error is the one the model reads, and no search
// is made.
func (st starts) resolveRolePower(ctx context.Context, role search.PledgeRole, named string) (string, roleSource, error) {
	if role == "" || strings.TrimSpace(named) != "" {
		return named, roleSource{}, nil
	}
	if st.pledge == nil {
		return "", roleSource{}, toolkit.UserError(noPledgeText(noPledgeFunctionWhy))
	}
	p, err := st.pledge(ctx)
	if err == nil && strings.TrimSpace(p.Name) == "" {
		err = &NoPledgedPowerError{Reason: PledgedPowerNotKnown}
	}
	if err != nil {
		var np *NoPledgedPowerError
		if !errors.As(err, &np) {
			np = &NoPledgedPowerError{Reason: PledgeCouldNotBeRead, Cause: err}
		}
		return "", roleSource{}, toolkit.UserErrorWithCause(noPledgeText(st.pledgeWhy(np.Reason)), np)
	}
	return p.Name, roleSource{fromPledge: true, pledge: p}, nil
}

// noPledgeFunctionWhy is why a server that was given no way to read the
// player's pledge cannot give the pledged Power.
const noPledgeFunctionWhy = "this server was started with no way to read the player's pledge."

// pledgeWhy says why the pledged Power cannot be given. The text of a folder
// problem names the flag and never a path, and serves every problem the
// folder can have, so it does not say the folder was not found.
func (st starts) pledgeWhy(r NoPledgedPower) string {
	switch r {
	case NoPledgeJournalFolder:
		return "the server could not use a journal folder to read the player's pledge from. " +
			"The journal folder is set with " + st.flag + " when the server starts."
	case NotPledged:
		return "the game's journal files do not show the player pledged to a Power."
	case PledgedPowerNotKnown:
		return "the game's journal files do not say which Power the player is pledged to."
	default:
		return "the player's pledge could not be read just now."
	}
}

// askForRolePower is what every text of a role search with no Power to
// search for ends with.
const askForRolePower = "Ask the user which Power to search for, and call again with it as " + rolePowerArg + "."

// noPledgeText is the text the model reads for a role search that named no
// Power when the pledged Power cannot be given: no Power was named, why the
// server cannot supply one, and what to do.
func noPledgeText(why string) string {
	return "No " + rolePowerArg + " was named, and the server cannot supply the Power the player is pledged to: " +
		why + " " + askForRolePower
}

// pledgeOut is what a find_systems answer says of the Power its rows' roles
// are for. Every field is absent when the call has no role and no
// role_power, so such an answer is what it always was.
type pledgeOut struct {
	RolePower               string `json:"role_power,omitempty" jsonschema:"Spansh's name for the Power each row's pledge_role is for: the input's role_power, or, when pledge_role was given without it, the Power the game's journal says the player is pledged to. Absent when the call gave neither pledge_role nor role_power."`
	RolePowerIsPledgedPower bool   `json:"role_power_is_pledged_power,omitempty" jsonschema:"True when role_power was not named in the call: it is the Power the game's journal says the player is pledged to, and the search sent Spansh its name, or, for undermining, the name of every other Power. Absent when role_power was named, or the call has no role."`
	PledgeAsOf              string `json:"pledge_as_of,omitempty" jsonschema:"When the game's journal last said anything of the player's pledge, in UTC (RFC 3339). Present only when role_power_is_pledged_power is."`
}

// out returns what an answer says of the Power of its roles, given power,
// the page's RolePower in the source's spelling.
func (r roleSource) out(power string) pledgeOut {
	o := pledgeOut{RolePower: power}
	if r.fromPledge && power != "" {
		o.RolePowerIsPledgedPower = true
		o.PledgeAsOf = timestamp(r.pledge.AsOf)
	}
	return o
}

// toolError turns an error of a search whose role is r's into the error the
// model reads, and decides what the log gets, from with where the search
// started. A search whose Power the call named is worded and logged as from
// says. A search whose Power came from the journal logs no text that can
// carry the Power's name, as a search from the player's system logs none of
// the system's: a Power the source does not list is worded as the journal's
// (journalPowerUnknownText), and logs nothing of it; anything else is worded
// and logged as for a search from the player's system, whether or not the
// system was named.
func (r roleSource) toolError(from start, err error, props map[string]string) error {
	if !r.fromPledge {
		return from.toolError(err, props)
	}
	if text, ok := journalPowerUnknownText(err, r.pledge.Name); ok {
		return toolkit.UserError(text)
	}
	return from.journalToolError(err, props, true)
}

// journalPowerUnknownText is the text the model reads when err refuses the
// call for names the source's lists lack, power, the Power read from the
// journal, among them: the model typed no such name, so it blames no
// argument, says where the name came from, gives the source's Powers as a
// refusal lists them, and asks for a Power to be named. A name the call
// typed that the lists lack too keeps its ordinary words beside it. ok is
// false when err refuses no such name.
func journalPowerUnknownText(err error, power string) (string, bool) {
	var (
		refused *search.UnknownNamesError
		unnamed *search.UnknownNameError
		names   []*search.UnknownNameError
	)
	switch {
	case errors.As(err, &refused):
		names = refused.Names
	case errors.As(err, &unnamed):
		names = []*search.UnknownNameError{unnamed}
	default:
		return "", false
	}
	var journal *search.UnknownNameError
	var typed []*search.UnknownNameError
	for _, n := range names {
		if journal == nil && n.Vocabulary == search.VocabPower && n.Name == power {
			journal = n
			continue
		}
		typed = append(typed, n)
	}
	if journal == nil {
		return "", false
	}
	var b strings.Builder
	fmt.Fprintf(&b, "No %s was named, so the role was to be worked out for %q, the Power the game's journal says the player is pledged to; "+
		"%s lists no Power of that name.", rolePowerArg, journal.Name, sourceName)
	// A typed Power the list lacks gives the list in its own words.
	listedByTyped := false
	for _, n := range typed {
		if n.Vocabulary == search.VocabPower {
			listedByTyped = true
		}
	}
	if !listedByTyped {
		switch {
		case len(journal.Listed) > 0:
			fmt.Fprintf(&b, " Every %s %s lists, %d names: %s.", journal.Vocabulary, sourceName, len(journal.Listed), quoteAll(journal.Listed))
		case len(journal.Suggestions) > 0:
			names := journal.Suggestions[:min(len(journal.Suggestions), search.MaxSuggestions)]
			fmt.Fprintf(&b, " The closest names %s lists are: %s.", sourceName, quoteAll(names))
		}
	}
	if len(typed) == 0 {
		b.WriteString(" No search was made.")
	} else {
		// The typed names' own refusal, which says no search was made.
		b.WriteString(" " + refusalText(typed))
	}
	b.WriteString(" " + askForRolePower)
	return b.String(), true
}
