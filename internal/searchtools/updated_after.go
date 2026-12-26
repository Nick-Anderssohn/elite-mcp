package searchtools

import (
	"fmt"
	"strings"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds the one rule of updated_after, the argument of the six
// searches that keeps what the source updated since a time: how it is read,
// what is refused, its name in an error and its hint. Each tool declares the
// argument itself, since each schema text names the tool's own record: the
// three station searches in stationFilterArgs, find_bodies, find_stars and
// find_systems in their own input. The window, from the time given to now, is
// the domain's.

// updatedAfterFields maps the query field updated_after sets, by its Go name,
// to the argument, for the wording of errors.
var updatedAfterFields = map[string]string{"UpdatedAfter": "updated_after"}

// updatedAfterNotATime and updatedAfterLater are the refusals of the tools'
// own rules of updated_after, each with the value as given.
const (
	updatedAfterNotATime = "The argument updated_after has the value %q, which is not a time this tool reads. " +
		"Give a time with its zone, for example 2026-12-09T07:00:00Z, or a date, for example 2026-12-09, and call again."
	updatedAfterLater = "The argument updated_after has the value %q, which is later than now, so no record can have been updated since. " +
		"Give an earlier time, or leave updated_after out, and call again."
)

// readUpdatedAfter reads given, the value of updated_after, by the tools' own
// rules, against now, the tool's clock: a value blank once trimmed is none,
// the zero time; any other, once trimmed, is an RFC 3339 time with its zone,
// or a date YYYY-MM-DD, read as 00:00:00 UTC of that day, and no later than
// now. Any other value is refused, in the words of updatedAfterNotATime or
// updatedAfterLater, which quote the value as given. The rules are the tools',
// as find_commodity_markets' check is: the domain keeps UpdatedAfter as given,
// and its window, from UpdatedAfter to its own now, is never sent inverted.
//
// A handler calls it after the tool's own question is checked and before
// checkedStart, so a call it refuses reads no journal file and sends nothing.
func readUpdatedAfter(given string, now time.Time) (time.Time, error) {
	v := strings.TrimSpace(given)
	if v == "" {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		t, err = time.Parse(time.DateOnly, v)
	}
	if err != nil {
		return time.Time{}, toolkit.UserError(fmt.Sprintf(updatedAfterNotATime, given))
	}
	if t.After(now) {
		return time.Time{}, toolkit.UserError(fmt.Sprintf(updatedAfterLater, given))
	}
	return t, nil
}

// widenUpdatedAfter is what a hint suggests for updated_after, nothing for a
// blank value, which readUpdatedAfter reads as none.
func widenUpdatedAfter(given string) []string {
	if strings.TrimSpace(given) == "" {
		return nil
	}
	return []string{"give an earlier updated_after or leave it out"}
}
