package searchtools

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// This file holds what every sorted search shares at the edge: the argument
// sort_direction, the wording and the schema of the arguments, the row's
// sort_value, the sentence of the hint for a search in which nothing found has
// a value, and the text for an order whose field the source no longer lists.
// Which orders a tool takes, and the texts of its sort_by and of its sort_name,
// where an order of its takes a name, are the tool's own: its sort_by is of its
// search's own type of order. The rule for defaults and refusals is the
// domain's (search.SortOrder).

// The names of the arguments, for the texts that name them.
const (
	sortByArg        = "sort_by"
	sortDirectionArg = "sort_direction"
	sortNameArg      = "sort_name"
)

// sortDirectionArgs is the argument sort_direction. Its text is true of every
// search in which distance alone has a direction of its own, so each of those
// says the same; find_commodity_markets, whose price has one too, has a text of
// its own (marketSortArgs).
type sortDirectionArgs struct {
	SortDirection search.SortDirection `json:"sort_direction,omitempty" jsonschema:"The direction of sort_by. ascending: the lowest number, the earliest time or the first word first. descending: the highest, the latest or the last first. Given without sort_by, it applies to the order the search has without one."`
}

// sortArgFields maps the query fields of an order, by their Go names, to the
// properties that set them, for error wording.
var sortArgFields = map[string]string{
	"Sort.By":        sortByArg,
	"Sort.Direction": sortDirectionArg,
}

// sortNameFields is sortArgFields for the name of an order, for a search with
// an order that takes one.
var sortNameFields = map[string]string{"Sort.Name": sortNameArg}

// sortArgProps returns the schema refinements of sort_by, whose values are
// orders, and of sort_direction. Neither has a default in the schema: the SDK
// would fill it in before the domain could tell a direction that was given from
// one that was not, so the texts state the defaults instead.
func sortArgProps[O ~string](orders []O) map[string]toolkit.Prop {
	return map[string]toolkit.Prop{
		sortByArg:        {Enum: strs(orders)},
		sortDirectionArg: {Enum: strs(search.AllSortDirections())},
	}
}

// sortValueOut is the property sort_value of a row. The SDK gives an any no
// type in the schema, so the text says what it can be; it is true of every
// search, so each says the same. nil, and only nil, leaves it out: a 0 is
// shown.
type sortValueOut struct {
	SortValue any `json:"sort_value,omitempty" jsonschema:"What the row was sorted by, given for every order that needs sort_direction: a number, in the unit the order's name gives, if any, such as ly or percent, and not rounded as the row's own property can be; a time, in UTC (RFC 3339); or Spansh's own word, such as Fortified, which can differ from the word of the arguments and of the row. Absent for any other order, and when Spansh has no value for the row."`
}

// sortValueOf is how an answer shows what a row was sorted by: a number to
// sortValueDigits significant digits, a time as every time of an answer is
// written, the source's word as it is, and nothing for no value.
func sortValueOf(v search.SortValue) sortValueOut {
	if n, ok := v.Number(); ok {
		return sortValueOut{SortValue: significant(n)}
	}
	if at, ok := v.Time(); ok {
		return sortValueOut{SortValue: timestamp(at)}
	}
	if w, ok := v.Word(); ok {
		return sortValueOut{SortValue: w}
	}
	return sortValueOut{}
}

// sortValueDigits is how many significant digits of a number sort_value
// shows: enough that rows that differ show it, and few enough that the noise of
// multiplying a fraction by 100 is gone. Decimals would not do, since a very
// small number would show as 0.
const sortValueDigits = 12

// significant rounds v to sortValueDigits significant digits. The error of
// reading the digits back can be ignored: FormatFloat writes nothing ParseFloat
// cannot read, and no number overflows, since the largest float64 rounds down
// at that many digits.
func significant(v float64) float64 {
	rounded, _ := strconv.ParseFloat(strconv.FormatFloat(v, 'g', sortValueDigits, 64), 64)
	return rounded
}

// orderWords is how a hint names the order o: its name, and for one that takes
// a name that name too, as the call gave it.
func orderWords[O ~string](o search.SortOrder[O]) string {
	if name := strings.TrimSpace(o.Name); name != "" {
		return string(o.By) + " of " + name
	}
	return string(o.By)
}

// noSortValueHint is the sentence of a hint for a search by order in which the
// source has no value for anything it found, of kind k. order names the order
// (orderWords).
func noSortValueHint(order string, k searchKind) string {
	return fmt.Sprintf("%s has no value for %s for any %s it found for this search, so the rows are in no order of it.",
		sourceName, order, k.one)
}

// addHint returns hint with sentence after it, or sentence alone when there is
// no hint.
func addHint(hint, sentence string) string {
	if hint == "" {
		return sentence
	}
	return hint + " " + sentence
}

// orderMissingText is what the model reads when the field an order stands for
// is not in the source's own list of sortable fields any more: the order and
// the field, that the source has probably renamed it, that no search was made,
// that the server must be updated before it can sort so again, and that a
// search by another order still can be made. It is no valueMissingText, since
// the field can still be filtered on. Nothing came back from a search, so it
// says nothing of an answer.
func orderMissingText(e *search.SourceOrderMissingError) string {
	return fmt.Sprintf("%s's list of the fields this search can be sorted by no longer holds %q, which %s %s stands for: "+
		"%s has probably renamed it. No search was made. "+
		"This server must be updated before it can sort by %s again; tell the user. "+
		"A search by another order, or with no %s, can still be made.",
		sourceName, e.Field, sortByArg, e.Order, sourceName, e.Order, sortByArg)
}
