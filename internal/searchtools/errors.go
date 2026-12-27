package searchtools

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// problemText says, for each problem the domain reports, what is wrong with
// the value and what to try. {other} stands for the argument the error's Other
// names.
var problemText = map[search.Problem]struct{ what, try string }{
	search.ProblemMissing:   {"is empty, and a value is required", "Give it a value and call again."},
	search.ProblemNegative:  {"is negative", "Use a value above 0, or leave it out."},
	search.ProblemNotFinite: {"is not a finite number", "Use an ordinary number, or leave it out."},
	search.ProblemAboveMax:  {"is above the largest value allowed", "Use a value within the limit the tool's input schema gives."},
	search.ProblemBelowMin:  {"is below the least value allowed", "Use a value no lower than the minimum the tool's input schema gives, or leave it out."},
	search.ProblemNotInSet:  {"is not one of the allowed values", "Use one of the values the tool's input schema lists."},
	// Only find_systems reports it, for factions_present, whose value is
	// then how many different factions it and controlling_faction name.
	search.ProblemAboveJointMax: {
		fmt.Sprintf("is the number of different minor factions factions_present and controlling_faction name together, above the %d they may name together", search.MaxFactions),
		fmt.Sprintf("Name at most %d different factions in factions_present and controlling_faction together, and call again.", search.MaxFactions),
	},
	// Only find_systems reports it, for factions_absent, whose value is then
	// the name as the caller wrote it there.
	search.ProblemContradicts: {
		"names a faction the same call asks to be present or in control",
		"A faction cannot be asked for both ways: name it in one place, and call again.",
	},
	// Only find_systems reports it, for controlling_power, power_state and
	// powers, whose first value that cannot go with the role asked for is
	// then the value.
	search.ProblemNotWithRole: {
		"cannot be given together with the pledge_role asked for",
		"Leave one of the two out and call again.",
	},
	// Only the three station searches report it, for carrier_docking_access,
	// whose first value is then the value.
	search.ProblemNeedsFleetCarriers: {
		"narrows the fleet carriers alone, and this search leaves every fleet carrier out",
		"Set include_fleet_carriers to true, or leave carrier_docking_access out, and call again.",
	},
	// Only find_commodity_markets reports it, for a price limit of the
	// intent not asked for.
	search.ProblemWrongSide: {
		"is a limit of the other intent: buying takes max_price_cr, the most to pay, and selling min_price_cr, the least to be paid",
		"Give {other} instead, or correct intent, and call again.",
	},
	// find_systems reports it, for the least of a pair of limits, and the three
	// station searches, for a limit of visits.
	search.ProblemLeastAboveMost: {
		"is above {other}, so nothing can meet both",
		"Lower it, raise {other}, or leave one of the two out, and call again.",
	},
	// find_ships_and_modules reports it, for max_ship_price_cr without ships;
	// plan_route words its own two (invalidRouteText).
	search.ProblemNeedsOther: {
		"narrows {other}, and the call gives no {other}",
		"Give {other} too, or leave this argument out, and call again.",
	},
	// Only the three station searches report it, for allegiance, whose value
	// is then independent.
	search.ProblemOnlyAlone: {
		"is given together with another allegiance, and " + sourceName + " cannot look for both at once",
		"Search twice, once with independent alone and once with the others.",
	},
	// Every sorted search reports it, for sort_by, whose value is then an order
	// that has no direction of its own.
	search.ProblemNeedsDirection: {
		"needs {other}, since it has no direction of its own",
		fmt.Sprintf("Give {other} too and call again: %s puts the lowest number, the earliest time or the first word first, "+
			"and %s the highest number, the latest time or the last word first.", search.SortAscending, search.SortDescending),
	},
	// The next two are for sort_by, whose value is then the order, and hold no
	// word that is true of one kind of search alone.
	search.ProblemNeedsName: {
		"needs {other}, which says which one to sort by",
		"Give {other} too and call again; its text in the tool's input schema says what it names.",
	},
	// The order can be the search's default, when the call gives no sort_by.
	search.ProblemTakesNoName: {
		"takes no {other}, whether it was given or is the default",
		"Leave {other} out, or give sort_by an order that takes one, and call again.",
	},
	// Only the three station searches report the next three, for visits: the
	// first two for a figure, the third for an end of a limit.
	search.ProblemNoLimit: {
		"has neither a min nor a max, so it limits nothing",
		"Give it a min, a max or both, or leave that limit out, and call again.",
	},
	search.ProblemRepeated: {
		"is given more than once, and each figure takes one limit",
		"Give the figure once, with its min and its max together, and call again.",
	},
	search.ProblemNotWhole: {
		"has a fraction, and the figure it limits is a count",
		"Use a whole number and call again; of the figures, trending_24h alone takes fractions.",
	},
	// Only plan_route reports it, for plot_id.
	search.ProblemNotAnID: {
		"cannot be the id of a route",
		"Give the plot_id exactly as the earlier answer gave it, or ask for the route again.",
	},
}

// toolError turns an error from the search domain into the error the model
// reads. props maps a query field's Go name, as an InvalidQueryError or an
// UnknownSystemError names it, to the tool's property name. An error that is
// not one of the domain's is returned unchanged, so toolkit logs it and shows
// its generic message.
func toolError(err error, props map[string]string) error {
	if out, ok := domainError(err, props); ok {
		return out
	}
	return err
}

// contractText is what the model reads when the source broke its contract.
const contractText = sourceName + " returned something that does not match the search, so nothing is shown. " +
	"Its search format may have changed. The details are in the server's log; tell the user, so they can check it."

// domainError is toolError for an error of the search domain, with ok
// false for any other error.
func domainError(err error, props map[string]string) (out error, ok bool) {
	var (
		invalid  *search.InvalidQueryError
		unknown  *search.UnknownSystemError
		refused  *search.UnknownNamesError
		unnamed  *search.UnknownNameError
		noRow    *search.NoStationOfTheNameError
		unavail  *search.SourceUnavailableError
		missing  *search.SourceValueMissingError
		unsorted *search.SourceOrderMissingError
		contract *search.SourceContractError
	)
	switch {
	case errors.As(err, &invalid):
		return toolkit.UserError(invalidQueryText(invalid, props)), true
	case errors.As(err, &unknown):
		return toolkit.UserError(unknownSystemText(unknown, props)), true
	case errors.As(err, &refused):
		return toolkit.UserError(refusalText(refused.Names)), true
	case errors.As(err, &unnamed):
		switch unnamed.Vocabulary {
		case search.VocabStation:
			return toolkit.UserError(unknownStationText(unnamed)), true
		case search.VocabBody:
			return toolkit.UserError(unknownBodyText(unnamed)), true
		case search.VocabFaction:
			return toolkit.UserError(unknownFactionText(unnamed)), true
		}
		return toolkit.UserError(refusalText([]*search.UnknownNameError{unnamed})), true
	case errors.As(err, &noRow):
		// Only station_market gets it; the text is the tool's own.
		return toolkit.UserError(noStationOfTheNameText(noRow)), true
	case errors.As(err, &unavail):
		if unavail.RetryLater {
			return toolkit.UserError(sourceName + " could not be reached, or is limiting requests, so the search did not run. Try again shortly."), true
		}
		// The one failure that a later call will not fix: an answer too
		// large to read.
		return toolkit.UserError(sourceName + "'s answer to this search was too large to read, so nothing is shown. Narrow the search or ask for a smaller limit, and call again."), true
	// A value or an order's field missing from the source's list wraps a
	// contract error, so the two come before the text of any other.
	case errors.As(err, &missing):
		return toolkit.UserErrorWithCause(valueMissingText(missing), contractCause(&missing.SourceContractError)), true
	case errors.As(err, &unsorted):
		return toolkit.UserErrorWithCause(orderMissingText(unsorted), contractCause(&unsorted.SourceContractError)), true
	case errors.As(err, &contract):
		return toolkit.UserErrorWithCause(contractText, contractCause(contract)), true
	default:
		return nil, false
	}
}

// valueMissingText is what the model reads when a string the search needs
// is not in the source's own list any more: the argument's value that stands
// for it, when the error has one, and the string; that the source has
// probably renamed it; that no search was made; and that the server must be
// updated before it can ask for it again. With a value, the other values are
// not affected, since the string is checked only for a value the call named.
// Without one, the string is checked on every search of this kind whatever
// the call gives, so no such search can be made and another value is no way
// round it. Nothing came back from a search, so it says nothing of an
// answer.
func valueMissingText(e *search.SourceValueMissingError) string {
	var b strings.Builder
	switch {
	case e.Value == "":
		fmt.Fprintf(&b, "This search needs %q from %s's %s list, which no longer holds it: %s has probably renamed it. ",
			e.Missing, sourceName, e.List, sourceName)
	case e.Value == e.Missing:
		fmt.Fprintf(&b, "The value %q is no longer in %s's %s list: %s has probably renamed it. ",
			e.Value, sourceName, e.List, sourceName)
	default:
		fmt.Fprintf(&b, "The value %q stands for %q, which %s's %s list no longer holds: %s has probably renamed it. ",
			e.Value, e.Missing, sourceName, e.List, sourceName)
	}
	b.WriteString("No search was made. ")
	if e.Value == "" {
		fmt.Fprintf(&b, "This server checks %q on every search of this kind, whatever values the call gives, "+
			"so no such search can be made until the server is updated; tell the user. "+
			"Do not call again with other values: each such call fails the same way.", e.Missing)
	} else {
		fmt.Fprintf(&b, "This server must be updated before it can search for %q again; tell the user. "+
			"The other values are not affected: a search that leaves %q out can still be made.", e.Value, e.Value)
	}
	return b.String()
}

// invalidQueryText is the text of a query the domain refuses: the argument,
// its value, what is wrong and what to try, with any second argument the
// error names. A field props does not hold is named as the domain names it.
func invalidQueryText(e *search.InvalidQueryError, props map[string]string) string {
	argument := func(field string) string {
		if name, ok := props[field]; ok {
			return name
		}
		return field
	}
	p, ok := problemText[e.Problem]
	if !ok {
		p.what, p.try = fmt.Sprintf("is not valid (%s)", e.Problem), "Correct it and call again."
	}
	withOther := strings.NewReplacer("{other}", argument(e.Other))
	return fmt.Sprintf("The argument %s has the value %q, which %s. %s",
		argument(e.Field), e.Value, withOther.Replace(p.what), withOther.Replace(p.try))
}

// unknownSystemText names the argument the unknown name came from: props
// maps the error's Field, which search.Service always sets, to it.
func unknownSystemText(e *search.UnknownSystemError, props map[string]string) string {
	arg, ok := props[e.Field]
	if !ok {
		arg = e.Field
	}
	if len(e.Candidates) == 0 {
		return fmt.Sprintf("No system is named exactly %q, and "+sourceName+" offered no similar names. "+
			"Check the spelling of %s with the user and call again.", e.Name, arg)
	}
	names := e.Candidates[:min(len(e.Candidates), search.MaxSuggestions)]
	return fmt.Sprintf("No system is named exactly %q. "+sourceName+" offered these names instead: %s. "+
		"If one of them is the system the user meant, call again with it as %s; otherwise check the spelling with the user.",
		e.Name, quoteAll(names), arg)
}

// unknownStationText is the text of a station name the source's lookup did
// not offer. A station has no list, so it gives the lookup's own names.
func unknownStationText(e *search.UnknownNameError) string { return notOfferedText(e, "") }

// unknownBodyText is that of a body's name, which is looked up as a station's
// is. It says too that the source holds only the bodies players have scanned,
// so a name the game shows can be one it lacks.
func unknownBodyText(e *search.UnknownNameError) string {
	return notOfferedText(e, sourceName+" holds only bodies that players have scanned. ")
}

// notOfferedText is the text of a name that the source looks up, and has no
// list of, when no name the lookup offers is the one given: the lookup's own
// names, what is known of what the source holds, which note says, with a space
// at its end, and what to do.
func notOfferedText(e *search.UnknownNameError, note string) string {
	if len(e.Suggestions) == 0 {
		return fmt.Sprintf("No %s is named %q, and "+sourceName+" lists no similar names. "+note+
			"Check the name with the user and call again.", e.Vocabulary, e.Name)
	}
	names := e.Suggestions[:min(len(e.Suggestions), search.MaxSuggestions)]
	return fmt.Sprintf("No %s is named %q. The closest names "+sourceName+" lists are: %s. "+note+
		"If one of them is what the user meant, call again with that name; otherwise check the name with the user.",
		e.Vocabulary, e.Name, quoteAll(names))
}

// unknownFactionText is the text of a minor faction's name that is in no
// system of the source's data: its name lookup offered no name that matches
// it, and no system lists a faction named exactly so. A faction has no list,
// so it gives the lookup's own closest names. It does not say that no search
// was made: the search for the name as typed may have been.
func unknownFactionText(e *search.UnknownNameError) string {
	if len(e.Suggestions) == 0 {
		return fmt.Sprintf("No %s is named %q in "+sourceName+"'s data: its name lookup offers no similar name, "+
			"and no system lists a faction named exactly so. "+
			"Check the name with the user and call again, writing it exactly as the game spells it, capitals included.",
			e.Vocabulary, e.Name)
	}
	names := e.Suggestions[:min(len(e.Suggestions), search.MaxSuggestions)]
	return fmt.Sprintf("No %s is named %q in "+sourceName+"'s data: its name lookup offers no such name, "+
		"and no system lists a faction named exactly so. The closest names the lookup offers are: %s. "+
		"If one of them is the faction the user meant, call again with that name; "+
		"otherwise check the name with the user, and write it exactly as the game spells it, capitals included.",
		e.Vocabulary, e.Name, quoteAll(names))
}

// closeMeans says what makes a name one of a refused name's closest names.
// It names every way search ranks one, and claims none of them for a given
// name: "Frame Shift Drive" is offered first for FSD, and is not spelled
// like it.
const closeMeans = "A name is close here when it differs only by a final s, writes out an abbreviation, " +
	"is close in spelling, or shares a word with the name typed."

// refusalGroup is the unknown names of one list, in the order typed, with
// the list itself when a refusal gives it.
type refusalGroup struct {
	vocab  search.OpenVocabulary
	names  []*search.UnknownNameError
	listed []string // the whole list, or nil when every name held it back
	size   int      // how many names the list holds
}

// refusalText is the text of a call refused for names its lists lack, as
// search gives them: the lists in the order resolved, the names of a list in
// the order typed. Each list is given once, whole, however many of its names
// were unknown, while the text stays within toolkit.ResultBudgetChars; a list
// that would take it past is left out whole, and the text says so with its
// count of names. The closest names are always given.
func refusalText(names []*search.UnknownNameError) string {
	groups := refusalGroups(names)
	show := make([]bool, len(groups))
	for i, g := range groups {
		if g.listed == nil {
			continue
		}
		show[i] = true
		if len(renderRefusal(groups, show)) > toolkit.ResultBudgetChars {
			show[i] = false
		}
	}
	return renderRefusal(groups, show)
}

// refusalGroups gathers names by their list, in the order of each list's
// first name.
func refusalGroups(names []*search.UnknownNameError) []refusalGroup {
	var groups []refusalGroup
	for _, n := range names {
		i := slices.IndexFunc(groups, func(g refusalGroup) bool { return g.vocab == n.Vocabulary })
		if i < 0 {
			groups = append(groups, refusalGroup{vocab: n.Vocabulary})
			i = len(groups) - 1
		}
		g := &groups[i]
		g.names = append(g.names, n)
		if g.listed == nil && len(n.Listed) > 0 {
			g.listed = n.Listed
		}
		g.size = max(g.size, n.ListSize, len(n.Listed))
	}
	return groups
}

// renderRefusal writes the refusal of groups, giving the list of each group
// show marks and saying of every other group's list that it is too long to
// show.
func renderRefusal(groups []refusalGroup, show []bool) string {
	var b strings.Builder
	sentence := func(s string) {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(s)
	}
	explained := false
	count := 0
	for i, g := range groups {
		for _, n := range g.names {
			count++
			if heldBack(n) {
				sentence(heldBackText(n))
				continue
			}
			if len(n.Suggestions) == 0 {
				sentence(fmt.Sprintf("No %s is named %q, and no name %s lists is close to it.", n.Vocabulary, n.Name, sourceName))
			} else {
				names := n.Suggestions[:min(len(n.Suggestions), search.MaxSuggestions)]
				sentence(fmt.Sprintf("No %s is named %q. Its closest names are: %s.", n.Vocabulary, n.Name, quoteAll(names)))
			}
			if !explained {
				sentence(closeMeans)
				explained = true
			}
		}
		switch {
		case g.listed == nil:
		case show[i]:
			sentence(listedSentence(g.vocab, g.listed))
		default:
			sentence(fmt.Sprintf("%s's %s list holds %d names, too many to show here.", sourceName, g.vocab, g.size))
		}
	}
	sentence("No search was made.")
	if count == 1 {
		sentence("Call again with the name the user meant.")
	} else {
		sentence("Call again with the name the user meant in place of each.")
	}
	sentence("If none of the names shown is what the user meant, try another name for it, or tell the user that " +
		sourceName + " does not list it.")
	return b.String()
}

// listedSentence is the sentence that gives a list of the source whole. Every
// text that shows a whole list writes it through here, so that all of them
// read alike.
func listedSentence(vocab search.OpenVocabulary, listed []string) string {
	return fmt.Sprintf("Every %s %s lists, %d names: %s.", vocab, sourceName, len(listed), quoteAll(listed))
}

// heldBack says whether search held the list of an unknown name back: it
// gave no list, and the list holds names.
func heldBack(n *search.UnknownNameError) bool {
	return n.Listed == nil && n.ListSize > 0
}

// heldBackText is the text of an unknown name of a long list that search
// held back: that no such name is listed, and then what heldBackNames says.
func heldBackText(n *search.UnknownNameError) string {
	return fmt.Sprintf("No %s is named %q. ", n.Vocabulary, n.Name) + heldBackNames(n)
}

// heldBackNames is what a text shows of a long list that search held back,
// after the sentence that says the name is not listed: the names that share
// a word with it or differ from it only by a final s, which are all search
// offers, and the count of the list. It shows nothing else of the list, and
// never calls what it shows the whole list.
func heldBackNames(n *search.UnknownNameError) string {
	return fmt.Sprintf("Every name %s lists that shares a word with it or differs from it only by a final s: %s. "+
		"%s's %s list holds %d names, and none of the others shares a word with %q.",
		sourceName, quoteAll(n.Suggestions), sourceName, n.Vocabulary, n.ListSize, n.Name)
}

// quoteAll writes names in quotes, with a comma and a space between them.
func quoteAll(names []string) string {
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = fmt.Sprintf("%q", n)
	}
	return strings.Join(quoted, ", ")
}

// contractCause is what the log gets for a contract breach: the source and
// the detail of what was broken, without the wrapped cause. The cause can
// hold a request URL, and the system lookup's URL carries the reference
// system the user named, which stays out of the log. The detail can quote a
// limit or a listed value from the query, as the log line of an unexpected
// error can.
func contractCause(e *search.SourceContractError) error {
	return &search.SourceContractError{Source: e.Source, Detail: e.Detail}
}
