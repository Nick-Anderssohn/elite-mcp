package search

import (
	"fmt"
	"strings"
)

// The errors below carry data, not prose for the model. The edge package
// that talks to the model writes its own text from the fields. Their Error
// methods are for logs.

// Problem says what is wrong with one field of a query.
type Problem string

// The problems Normalize reports.
const (
	ProblemMissing   Problem = "missing"    // a required value is empty
	ProblemNegative  Problem = "negative"   // a number is below 0
	ProblemNotFinite Problem = "not_finite" // a number is NaN or infinite
	ProblemAboveMax  Problem = "above_max"  // a number is above its limit
	ProblemBelowMin  Problem = "below_min"  // a number is above 0 but below its least value
	ProblemNotInSet  Problem = "not_in_set" // a value is outside its closed set, or not one this query may use
)

// InvalidQueryError reports that the query itself is wrong.
type InvalidQueryError struct {
	Field   string  // the query field, by its Go name, for example "Limit"
	Problem Problem // what is wrong with it
	Value   string  // the offending value, as text
}

func (e *InvalidQueryError) Error() string {
	return fmt.Sprintf("invalid query: %s %q: %s", e.Field, e.Value, e.Problem)
}

// UnknownSystemError reports that no system has exactly the name given.
type UnknownSystemError struct {
	// Field is the query field the name was given in, by its Go name, as
	// InvalidQueryError names it: ReferenceSystem for a search, From or To
	// for a distance. Service always sets it.
	Field      string
	Name       string   // the name given
	Candidates []string // the names the source's lookup returned, best first
}

func (e *UnknownSystemError) Error() string {
	field := ""
	if e.Field != "" {
		field = " in " + e.Field
	}
	return fmt.Sprintf("unknown system %q%s; the lookup returned [%s]", e.Name, field, strings.Join(e.Candidates, ", "))
}

// UnknownNameError reports that a name the caller gave is not in the source's
// list for its open vocabulary, so no search was made. For VocabStation,
// which has no list, it reports that the source's station-name lookup did
// not offer the name.
type UnknownNameError struct {
	Vocabulary OpenVocabulary // the list the name was looked for in, or VocabStation
	Name       string         // the name given
	// Suggestions are the closest names, best first, each once; at most
	// MaxSuggestions. When several names fit once a final "s" is dropped,
	// they are those names, in the list's order. For VocabStation they are
	// the lookup's own names, in its order.
	Suggestions []string
}

func (e *UnknownNameError) Error() string {
	return fmt.Sprintf("unknown %s %q; the closest names are [%s]", e.Vocabulary, e.Name, strings.Join(e.Suggestions, ", "))
}

// SourceUnavailableError reports that the source could not answer: a network
// failure, a timeout, a 5xx, a 429, or a response too large.
type SourceUnavailableError struct {
	Source     string // the source's name
	RetryLater bool   // true when the same call may succeed later
	Err        error  // the cause
}

func (e *SourceUnavailableError) Error() string {
	return fmt.Sprintf("%s unavailable (retry later: %t): %v", e.Source, e.RetryLater, e.Err)
}

func (e *SourceUnavailableError) Unwrap() error { return e.Err }

// SourceContractError reports that the source broke an assumption: a row
// does not satisfy the query, rows are out of order, a mapped value is
// missing from the source's own list, a response does not decode, or the
// source rejected a request built for it.
type SourceContractError struct {
	// Source is the source's name. It is empty when VerifyStations,
	// VerifyBodies, VerifySystems or VerifyStars caught the breach:
	// verification is written once for every source and does not know which
	// one answered.
	Source string
	Detail string // what was broken
	Err    error  // the cause, if any
}

func (e *SourceContractError) Error() string {
	src := e.Source
	if src == "" {
		src = "source"
	}
	if e.Err != nil {
		return fmt.Sprintf("%s broke its contract: %s: %v", src, e.Detail, e.Err)
	}
	return fmt.Sprintf("%s broke its contract: %s", src, e.Detail)
}

func (e *SourceContractError) Unwrap() error { return e.Err }
