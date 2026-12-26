package statetools

import (
	"strings"
	"unicode/utf8"

	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// The one check of a list of typed names that an answer echoes: bodies of
// exobiology_log, sections of career_statistics and factions of
// faction_reputation each go through it before the tracker is asked.

// maxNameRunes is the most characters, counted in runes, one such name may
// have: the answer gives back each name that was not found, so its budget
// holds them only within a bound.
const maxNameRunes = 100

// refuseNames refuses a list with a name that is empty or only spaces, in the
// words of blank, or one of more than maxNameRunes characters, in those of
// long. Neither may hold a name typed.
func refuseNames(names []string, blank, long string) error {
	for _, name := range names {
		if strings.TrimSpace(name) == "" {
			return toolkit.UserError(blank)
		}
		if utf8.RuneCountInString(name) > maxNameRunes {
			return toolkit.UserError(long)
		}
	}
	return nil
}
