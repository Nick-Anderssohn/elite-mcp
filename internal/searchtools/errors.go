package searchtools

import (
	"errors"
	"fmt"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// problemText says, for each problem the domain reports, what is wrong with
// the value and what to try.
var problemText = map[search.Problem]struct{ what, try string }{
	search.ProblemMissing:   {"is empty, and a value is required", "Give it a value and call again."},
	search.ProblemNegative:  {"is negative", "Use a value above 0, or leave it out."},
	search.ProblemNotFinite: {"is not a finite number", "Use an ordinary number, or leave it out."},
	search.ProblemAboveMax:  {"is above the largest value allowed", "Use a value within the limit the tool's input schema gives."},
	search.ProblemBelowMin:  {"is below the least value allowed", "Use a value no lower than the minimum the tool's input schema gives, or leave it out."},
	search.ProblemNotInSet:  {"is not one of the allowed values", "Use one of the values the tool's input schema lists."},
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
		unnamed  *search.UnknownNameError
		unavail  *search.SourceUnavailableError
		contract *search.SourceContractError
	)
	switch {
	case errors.As(err, &invalid):
		return toolkit.UserError(invalidQueryText(invalid, props)), true
	case errors.As(err, &unknown):
		return toolkit.UserError(unknownSystemText(unknown, props)), true
	case errors.As(err, &unnamed):
		return toolkit.UserError(unknownNameText(unnamed)), true
	case errors.As(err, &unavail):
		if unavail.RetryLater {
			return toolkit.UserError(sourceName + " could not be reached, or is limiting requests, so the search did not run. Try again shortly."), true
		}
		// The one failure that a later call will not fix: an answer too
		// large to read.
		return toolkit.UserError(sourceName + "'s answer to this search was too large to read, so nothing is shown. Narrow the search or ask for a smaller limit, and call again."), true
	case errors.As(err, &contract):
		return toolkit.UserErrorWithCause(contractText, contractCause(contract)), true
	default:
		return nil, false
	}
}

func invalidQueryText(e *search.InvalidQueryError, props map[string]string) string {
	name, ok := props[e.Field]
	if !ok {
		name = e.Field
	}
	p, ok := problemText[e.Problem]
	if !ok {
		p.what, p.try = fmt.Sprintf("is not valid (%s)", e.Problem), "Correct it and call again."
	}
	return fmt.Sprintf("The argument %s has the value %q, which %s. %s", name, e.Value, p.what, p.try)
}

// unknownSystemText names the argument the unknown name came from: props
// maps the error's Field to it. An error whose Field is empty names the
// reference system, which is what every such error was about before a tool
// took two systems; search.Service always sets Field, so only an error built
// by hand reaches that fallback.
func unknownSystemText(e *search.UnknownSystemError, props map[string]string) string {
	arg := originArgFields["ReferenceSystem"]
	if e.Field != "" {
		arg = e.Field
		if name, ok := props[e.Field]; ok {
			arg = name
		}
	}
	if len(e.Candidates) == 0 {
		return fmt.Sprintf("No system is named exactly %q, and "+sourceName+" offered no similar names. "+
			"Check the spelling of %s with the user and call again.", e.Name, arg)
	}
	names := e.Candidates[:min(len(e.Candidates), search.MaxSuggestions)]
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = fmt.Sprintf("%q", n)
	}
	return fmt.Sprintf("No system is named exactly %q. "+sourceName+" offered these names instead: %s. "+
		"If one of them is the system the user meant, call again with it as %s; otherwise check the spelling with the user.",
		e.Name, strings.Join(quoted, ", "), arg)
}

func unknownNameText(e *search.UnknownNameError) string {
	if len(e.Suggestions) == 0 {
		return fmt.Sprintf("No %s is named %q, and "+sourceName+" lists no similar names. "+
			"Check the name with the user and call again.", e.Vocabulary, e.Name)
	}
	names := e.Suggestions[:min(len(e.Suggestions), search.MaxSuggestions)]
	quoted := make([]string, len(names))
	for i, n := range names {
		quoted[i] = fmt.Sprintf("%q", n)
	}
	return fmt.Sprintf("No %s is named %q. The closest names "+sourceName+" lists are: %s. "+
		"If one of them is what the user meant, call again with that name; otherwise check the name with the user.",
		e.Vocabulary, e.Name, strings.Join(quoted, ", "))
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
