package search

import (
	"errors"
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
	ProblemBelowMin  Problem = "below_min"  // a number is below its least value, and not below 0, unless its field takes negative numbers
	ProblemNotInSet  Problem = "not_in_set" // a value is outside its closed set, or not one this query may use
	// ProblemAboveJointMax: a list, together with another field that shares
	// its limit, names more values than the limit allows. It is reported for
	// SystemQuery.FactionsPresent, which with ControllingFaction may name at
	// most MaxFactions different factions; Value is how many they name.
	ProblemAboveJointMax Problem = "above_joint_max"
	// ProblemContradicts: a value asks for the opposite of what another
	// field of the same query asks for. It is reported for
	// SystemQuery.FactionsAbsent, for a faction that, once resolved, is also
	// one FactionsPresent or ControllingFaction names; Value is the name as
	// the caller wrote it in FactionsAbsent. Service reports it after
	// resolving the names, so a search for a name typed as is may have been
	// made, but never the search the query asks for.
	ProblemContradicts Problem = "contradicts"
	// ProblemNotWithRole: a field has a value that cannot be given together
	// with the SystemQuery.PledgeRole asked for. It is reported for
	// ControllingPowers with any role, for PowerStates and Powers with
	// acquisition, and for PowerStates holding the unoccupied state with
	// reinforcement or undermining; Value is the field's first such value, as
	// normalised.
	ProblemNotWithRole Problem = "not_with_role"
	// ProblemNeedsFleetCarriers: a field narrows the fleet carriers of a
	// search that leaves every fleet carrier out. It is reported for
	// StationQuery.CarrierDockingAccesses without IncludeFleetCarriers; Value
	// is the first access given.
	ProblemNeedsFleetCarriers Problem = "needs_fleet_carriers"
	// ProblemWrongSide: a price limit belongs to the other side of the trade.
	// It is reported for MarketFilter.MaxPrice when selling and for MinPrice
	// when buying; Other is the limit of the side asked for.
	ProblemWrongSide Problem = "wrong_side"
	// ProblemLeastAboveMost: the least of a pair of limits is above its most,
	// so nothing can meet both. It is reported for the pairs of SystemQuery, a
	// faction's influence and the three Powerplay control figures, and for a
	// limit of StationQuery.Visits. Field is the least, Value its value, and
	// Other the most.
	ProblemLeastAboveMost Problem = "least_above_most"
	// ProblemNeedsOther: a field narrows what another asks for, and the query
	// does not ask for it. It is reported for StationQuery.MaxShipPrice
	// without Ships, for StationQuery.RareGood without HomeRareGoods, for
	// RouteQuery.InjectionGrade without Injections and for
	// RouteQuery.AlreadySupercharged without UseNeutronStars; Other is the
	// field that is missing.
	ProblemNeedsOther Problem = "needs_other"
	// ProblemOnlyAlone: a value of a list can only be given alone, and the
	// list holds others. It is reported for AllegianceIndependent in
	// StationQuery.Allegiances, which a source cannot ask for beside another;
	// Value is that value.
	ProblemOnlyAlone Problem = "only_alone"
	// ProblemNeedsDirection: a search was asked for by an order that has no
	// direction of its own, and the query gives none. It is reported for
	// SystemQuery.Sort and StationQuery.Sort, as Sort.By; Value is the order,
	// and Other the field of the direction, Sort.Direction.
	ProblemNeedsDirection Problem = "needs_direction"
	// ProblemNeedsName: a search was asked for by an order that takes a name,
	// and the query gives none, or a blank one. It is reported for a query's
	// Sort, as Sort.By; Value is the order, and Other the field of the name,
	// Sort.Name.
	ProblemNeedsName Problem = "needs_name"
	// ProblemTakesNoName: the query names something beside an order that takes
	// no name. It is reported for a query's Sort, as Sort.By; Value is the
	// order the search would have, which is its default when the query names
	// none, and Other the field of the name, Sort.Name.
	ProblemTakesNoName Problem = "takes_no_name"
	// ProblemNoLimit: a limit has neither of its two ends, so it asks for
	// nothing. It is reported for StationQuery.Visits, as Visits.Figure; Value
	// is the figure.
	ProblemNoLimit Problem = "no_limit"
	// ProblemRepeated: a list gives twice what it may give once. It is reported
	// for StationQuery.Visits, as Visits.Figure; Value is the figure.
	ProblemRepeated Problem = "repeated"
	// ProblemNotWhole: a number has a fraction, and what it limits is a count.
	// It is reported for StationQuery.Visits, as Visits.Min or Visits.Max.
	ProblemNotWhole Problem = "not_whole"
	// ProblemNotAnID: a text cannot be an id of the kind asked for. It is
	// reported for RoutePlotQuery.PlotID (see ValidPlotID).
	ProblemNotAnID Problem = "not_an_id"
)

// InvalidQueryError reports that the query itself is wrong.
type InvalidQueryError struct {
	Field   string  // the query field, by its Go name, for example "Limit"
	Problem Problem // what is wrong with it
	Value   string  // the offending value, as text
	// Other is the second field the problem is about, by its Go name, for a
	// problem that names one (ProblemWrongSide, ProblemLeastAboveMost,
	// ProblemNeedsOther, ProblemNeedsDirection, ProblemNeedsName and
	// ProblemTakesNoName), and empty for any other.
	Other string
}

func (e *InvalidQueryError) Error() string {
	other := ""
	if e.Other != "" {
		other = " " + e.Other
	}
	return fmt.Sprintf("invalid query: %s %q: %s%s", e.Field, e.Value, e.Problem, other)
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
// list for its open vocabulary, so no search was made. For VocabStation and
// VocabBody, which have no list, it reports that the source's lookup of such
// names did not offer the name. For VocabFaction, which has none either, it
// reports that the source's faction name lookup offered no name that matches
// it and that no system lists a faction named exactly so; the search that
// asked may have been made, and the search the call asked for was not. Service
// returns an unknown name of a list inside an *UnknownNamesError, and an
// unknown station, body or faction name alone.
type UnknownNameError struct {
	Vocabulary OpenVocabulary // the list the name was looked for in, or VocabStation, VocabBody or VocabFaction
	Name       string         // the name given, as typed
	// Suggestions are the closest names, best first, each once, in the order
	// resolveName gives (see Service.refusal). When Listed holds the list
	// there are at most MaxSuggestions. When a list longer than
	// MaxNamesListed is held back, Listed is nil and Suggestions holds
	// exactly the names that fit once a final "s" is dropped or share a word
	// with Name, at most MaxWordMatches. For VocabStation and VocabBody they
	// are the lookup's own names, in its order, at most MaxSuggestions. For
	// VocabFaction they are the lookup's names closest to Name by letters,
	// then those that share a word with it, each once, at most
	// MaxSuggestions.
	Suggestions []string
	// Listed is every name of the list, each once, in the list's order: for
	// a list of at most MaxNamesListed names always, and for a longer one
	// when no name, or more than MaxWordMatches, fit by an "s" or share a
	// word with Name. It is nil when the list is held back, and for
	// VocabStation, VocabBody and VocabFaction. It is the error's own copy.
	Listed []string
	// ListSize is how many names the list holds, each once; 0 for
	// VocabStation, VocabBody and VocabFaction.
	ListSize int
}

func (e *UnknownNameError) Error() string {
	return fmt.Sprintf("unknown %s %q; the closest names are [%s]; the list holds %d names",
		e.Vocabulary, e.Name, strings.Join(e.Suggestions, ", "), e.ListSize)
}

// UnknownNamesError reports every name of a call that its list does not
// hold, so no search was made: the lists in the order Service resolves them,
// the names of a list in the order typed, a name typed twice once. A call is
// refused once, with all of them. Unwrap gives each *UnknownNameError, so
// errors.As finds the first.
type UnknownNamesError struct {
	Names []*UnknownNameError // at least one
}

func (e *UnknownNamesError) Error() string {
	parts := make([]string, len(e.Names))
	for i, n := range e.Names {
		parts[i] = n.Error()
	}
	return strings.Join(parts, "; and ")
}

// Unwrap returns each unknown name's error, in order.
func (e *UnknownNamesError) Unwrap() []error {
	out := make([]error, len(e.Names))
	for i, n := range e.Names {
		out[i] = n
	}
	return out
}

// NoStationOfTheNameError reports that the source's station name lookup
// offered the name, but its station search found no station of that name
// among the kinds searched, so no market was read. Service.StationMarket
// returns it. A station of the name may be of a kind the search left out: a
// fleet carrier or a settlement, which the two switches say were searched or
// not.
type NoStationOfTheNameError struct {
	// Name is the name searched, as the lookup offered it: the first of the
	// spellings searched.
	Name string
	// IncludeFleetCarriers and IncludeSettlements are the query's switches:
	// whether fleet carriers and settlements were searched.
	IncludeFleetCarriers bool
	IncludeSettlements   bool
}

func (e *NoStationOfTheNameError) Error() string {
	return fmt.Sprintf("no station named %q among the kinds searched (fleet carriers %t, settlements %t)",
		e.Name, e.IncludeFleetCarriers, e.IncludeSettlements)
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
// missing from the source's own list (a *SourceValueMissingError, which
// wraps one), the field of an order is missing from the source's list of
// sortable fields (a *SourceOrderMissingError, which wraps one), a response does not decode, or the source rejected a request
// built for it.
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

// SourceValueMissingError reports that a string the adapter maps a value to
// is not in the source's own list for its field any more: the source has
// most likely renamed it, and the mapping is out of date. No search was
// made. It is a breach of the source's contract, and Unwrap gives the
// embedded SourceContractError, so errors.As finds one in it.
type SourceValueMissingError struct {
	// SourceContractError holds the source's name in Source and, in Detail,
	// what was broken, in the adapter's words, for the log.
	SourceContractError
	List string // the source's word for the list, such as "services"
	// Missing is the string the list no longer holds: one of the adapter's
	// own mapping, never a name the caller typed.
	Missing string
	// Value is the domain's value that maps to Missing, as a caller writes
	// it in an argument, such as "record_cleaner". It is empty when the
	// adapter knows no such value: a string the adapter checks for its own
	// sake, which no value the caller named need map to.
	Value string
}

func (e *SourceValueMissingError) Error() string { return e.SourceContractError.Error() }

// Unwrap returns the embedded SourceContractError.
func (e *SourceValueMissingError) Unwrap() error { return &e.SourceContractError }

// SourceOrderMissingError reports that the source's own list of the fields a
// kind of search can be sorted by no longer holds the field an order stands
// for: the source has most likely renamed it, and the mapping is out of date.
// No search was made, since a source may skip a sort key it does not know and
// say nothing. It is one type for every kind of search, and apart from
// SourceValueMissingError because the field can still be filtered on: only the
// order is lost. It is a breach of the source's contract, and Unwrap gives the
// embedded SourceContractError, so errors.As finds one in it.
type SourceOrderMissingError struct {
	// SourceContractError holds the source's name in Source and, in Detail,
	// what was broken, in the adapter's words, for the log.
	SourceContractError
	// List is the source's word for the list, with the kind of search it is
	// of, such as "systems sortable_fields".
	List  string
	Order string // the order, as a caller writes it, such as "power_undermining"
	Field string // the source's field for it, which the list no longer holds
}

func (e *SourceOrderMissingError) Error() string { return e.SourceContractError.Error() }

// Unwrap returns the embedded SourceContractError.
func (e *SourceOrderMissingError) Unwrap() error { return &e.SourceContractError }

// The errors of a route. Their Error methods leave out the plot's id, the
// systems and the figures, which must not reach a log; the fields hold them.

// MinFuelError reports a least fuel to keep that is not below what the main
// tank of the ship holds, so that no fuel is left to jump with. Nothing was
// sent.
type MinFuelError struct {
	MinFuelLeft int     // as asked, in tonnes
	MainTank    float64 // of the ship, in tonnes
}

func (e *MinFuelError) Error() string {
	return "the least fuel to keep is not below what the main tank holds"
}

// SameSystemError reports a route that starts and ends in the same system. No
// plot was started.
type SameSystemError struct {
	Name string // the system's canonical name
}

func (e *SameSystemError) Error() string { return "the route starts and ends in the same system" }

// RouteStartProblem says why a start gave no plot. It is a closed set.
type RouteStartProblem string

// The problems, in the order AllRouteStartProblems returns them.
const (
	// StartNeverLeft: the request never reached the source, so nothing is
	// being plotted.
	StartNeverLeft RouteStartProblem = "never_left"
	// StartRefused: the source refused it, so nothing is being plotted.
	StartRefused RouteStartProblem = "refused"
	// StartLost: it was sent, and no usable answer came, so the source may be
	// plotting it.
	StartLost RouteStartProblem = "lost"
)

// AllRouteStartProblems returns every RouteStartProblem in a fixed order. Each
// call returns a new slice.
func AllRouteStartProblems() []RouteStartProblem {
	return []RouteStartProblem{StartNeverLeft, StartRefused, StartLost}
}

// RouteStartError reports that a start gave no plot. After a StartLost the
// same request may be made again, and any other is refused for a while.
type RouteStartError struct {
	Problem RouteStartProblem
	Status  int // the HTTP status of a StartRefused, and 0 otherwise
	// RetryLater says of a StartRefused that the source is limiting requests,
	// so that the same start may succeed later.
	RetryLater bool
	Err        error // the cause, if any
}

func (e *RouteStartError) Error() string {
	text := "no plot was started: " + string(e.Problem)
	if e.Status != 0 {
		text += fmt.Sprintf(" with HTTP status %d", e.Status)
	}
	if e.Err != nil {
		text += ": " + e.Err.Error()
	}
	return text
}

func (e *RouteStartError) Unwrap() error { return e.Err }

// asStartError returns the *RouteStartError in err, and whether there is one.
func asStartError(err error) (*RouteStartError, bool) {
	var e *RouteStartError
	ok := errors.As(err, &e)
	return e, ok
}

// UnreadablePlotError reports that the source said that a plot has ended, and
// that the rest of its answer cannot be read. Such a plot no longer runs, which
// Err, the cause, does not say by itself.
type UnreadablePlotError struct {
	Err error
}

func (e *UnreadablePlotError) Error() string {
	return "a plot has ended, and its answer cannot be read: " + e.Err.Error()
}

func (e *UnreadablePlotError) Unwrap() error { return e.Err }

// hasEnded reports whether err, of a question after a plot, says that the plot
// has ended.
func hasEnded(err error) bool {
	var e *UnreadablePlotError
	return errors.As(err, &e)
}

// RouteBusyReason says what holds a new route back. It is a closed set.
type RouteBusyReason string

// The reasons, in the order AllRouteBusyReasons returns them.
const (
	// BusyRunning: another route is being plotted. The source was asked, and
	// did not say that it has ended.
	BusyRunning RouteBusyReason = "running"
	// BusyStarting: a start has no answer yet. It can be the same route's,
	// when the call's time ended before that answer came.
	BusyStarting RouteBusyReason = "starting"
	// BusyLost: the answer to the start of another route was lost a short
	// while ago, and the source may be plotting it.
	BusyLost RouteBusyReason = "lost"
)

// AllRouteBusyReasons returns every RouteBusyReason in a fixed order. Each
// call returns a new slice.
func AllRouteBusyReasons() []RouteBusyReason {
	return []RouteBusyReason{BusyRunning, BusyStarting, BusyLost}
}

// RouteBusyError reports that a route was not started because one plot is
// asked for at a time.
type RouteBusyError struct {
	Reason RouteBusyReason
	PlotID string // of the route in the way, for BusyRunning
	// From and To name the systems of the route in the way. Each is empty when
	// it is not known, which it can be for BusyRunning alone.
	From, To string
}

func (e *RouteBusyError) Error() string {
	return "no plot was started: another is in the way (" + string(e.Reason) + ")"
}

// PlotError is every error of a call about a plot the source has given an id
// for. Err says what is wrong: ErrNoSuchPlot; a *NoRouteError; a
// *SourceUnavailableError, when the source did not answer; a
// *SourceContractError, when its answer cannot be read or fails the check; an
// *UnreadablePlotError around one of those two, when the answer says that the
// plot has ended and cannot be read beyond that; or another error of the
// source's.
type PlotError struct {
	PlotID string
	Err    error
}

func (e *PlotError) Error() string { return "a plotted route: " + e.Err.Error() }

func (e *PlotError) Unwrap() error { return e.Err }

// ErrNoSuchPlot reports that the source knows no plot of the id. It comes
// inside a *PlotError.
var ErrNoSuchPlot = errors.New("the source knows no such plot")

// NoRouteError reports that a plot ended without a route. It comes inside a
// *PlotError. Nothing of a partial route is in it.
type NoRouteError struct {
	// From and To name the two systems asked for. Each is empty when the
	// source's echo does not name it.
	From, To string
	// Reason is the source's own word for why, at most MaxRouteReasonChars
	// characters of it. It can be empty.
	Reason string
}

func (e *NoRouteError) Error() string { return "the source found no route" }

// unanswered reports whether err says that the source did not answer, and may
// answer later.
func unanswered(err error) bool {
	var e *SourceUnavailableError
	return errors.As(err, &e) && e.RetryLater
}
