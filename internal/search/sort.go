package search

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// This file holds what every sorted search shares: the shape of an order, the
// rule for its default and its refusals, the value a row was sorted by, and
// the check that a page is in order. Which orders a search has is a list of
// that kind of search's own, such as SystemOrder and StationSort in vocab.go.

// SortOrder is the order of a search's rows: what they are sorted by, one of
// the orders O of one kind of search, and which way.
type SortOrder[O ~string] struct {
	By        O             // empty means the search's default
	Direction SortDirection // empty means the order's own, for one that has its own
	// Name says which one, for an order that takes a name, as economy_share of
	// a station search takes an economy, and is empty for any other. A caller
	// writes it as it likes; Service replaces it with the source's exact
	// spelling before searching.
	Name string
}

// orderRules are what one kind of search says of its orders, for normalize.
type orderRules[O ~string] struct {
	all       []O // the closed list
	byDefault O   // the order of a query that names none
	// own is the direction an order of all has when the query gives none, or
	// empty for one that needs a direction.
	own func(O) SortDirection
	// names is the open vocabulary the name an order of all takes is of, or
	// empty for one that takes no name.
	names func(O) OpenVocabulary
}

// normalize returns o with its defaults filled in: the search's own order when
// it names none, and the direction of an order that has one of its own when it
// gives none. The name's surrounding spaces are removed, and a blank one is
// none. field is the query field that holds o, by its Go name.
//
// Rejected: an order outside the search's list and a direction outside
// AllSortDirections (ProblemNotInSet, for field.By and field.Direction); an
// order that needs a direction and has none (ProblemNeedsDirection, for
// field.By, with field.Direction in Other): a guessed one would answer "the
// highest" with the lowest; an order that takes a name and has none
// (ProblemNeedsName); and a name beside an order that takes none, also when the
// query names no order (ProblemTakesNoName). The last two are for field.By,
// whose value is the order the search would have, with field.Name in Other.
func (o SortOrder[O]) normalize(field string, rules orderRules[O]) (SortOrder[O], error) {
	n := o
	if n.By == "" {
		n.By = rules.byDefault
	}
	if !slices.Contains(rules.all, n.By) {
		return SortOrder[O]{}, invalid(field+".By", ProblemNotInSet, string(n.By))
	}
	if n.Direction == "" {
		n.Direction = rules.own(n.By)
		if n.Direction == "" {
			return SortOrder[O]{}, invalidWith(field+".By", ProblemNeedsDirection, string(n.By), field+".Direction")
		}
	}
	if !slices.Contains(AllSortDirections(), n.Direction) {
		return SortOrder[O]{}, invalid(field+".Direction", ProblemNotInSet, string(n.Direction))
	}
	n.Name = strings.TrimSpace(o.Name)
	switch takesName := rules.names(n.By) != ""; {
	case takesName && n.Name == "":
		return SortOrder[O]{}, invalidWith(field+".By", ProblemNeedsName, string(n.By), field+".Name")
	case !takesName && n.Name != "":
		return SortOrder[O]{}, invalidWith(field+".By", ProblemTakesNoName, string(n.By), field+".Name")
	}
	return n, nil
}

// resolveSortName replaces the name of o, a normalised order, with the source's
// own spelling, through r with the call's other names, from the vocabulary that
// names gives for the order. It fetches no list for an order with no name.
func resolveSortName[O ~string](ctx context.Context, r *nameResolver, o *SortOrder[O], names func(O) OpenVocabulary) error {
	if o.Name == "" {
		return nil
	}
	found, err := r.names(ctx, names(o.By), []string{o.Name})
	if err != nil {
		return err
	}
	o.Name = found[0]
	return nil
}

// systemOrderRules are the orders of a system search: by distance unless the
// query names another, and by distance alone with a direction of its own,
// nearest first.
func systemOrderRules() orderRules[SystemOrder] {
	return orderRules[SystemOrder]{
		all:       AllSystemOrders(),
		byDefault: SystemOrderDistance,
		own: func(o SystemOrder) SortDirection {
			if o == SystemOrderDistance {
				return SortAscending
			}
			return ""
		},
		names: func(SystemOrder) OpenVocabulary { return "" },
	}
}

// stationOrderRules are the orders of a station search whose market part is
// market, nil for none: those of StationSortsFor, by price unless the query
// names another with a market part, and by distance without one. Two have a
// direction of their own: distance, nearest first, and price, best first, which
// is the cheapest when buying and the best-paying when selling.
func stationOrderRules(market *MarketFilter) orderRules[StationSort] {
	rules := orderRules[StationSort]{
		all:       StationSortsFor(market != nil),
		byDefault: SortDistance,
		own: func(s StationSort) SortDirection {
			switch {
			case s == SortPrice && market.Side == SideSell:
				return SortDescending
			case s == SortPrice, s == SortDistance:
				return SortAscending
			}
			return ""
		},
		names: StationSort.NameVocabulary,
	}
	if market != nil {
		rules.byDefault = SortPrice
	}
	return rules
}

// sortValueKind is what a SortValue holds.
type sortValueKind int

const (
	sortValueNone sortValueKind = iota // the zero SortValue
	sortValueNumber
	sortValueTime
	sortValueWord
)

// SortValue is what the source sorted one row by: a number, in the unit the
// order's name gives; a time; a word of the source's own, exactly as it writes
// it; or, as the zero value, nothing, when the source has no value for the row.
// A 0 is a number and never nothing. A source reads it from the very field it
// sorted by, so it can differ from the row's own field of the same name, which
// holds the domain's word or a 0 for a figure the source does not give. The
// order check and what a tool shows both read it.
type SortValue struct {
	kind   sortValueKind
	number float64
	at     time.Time
	word   string
}

// SortNumber is the value of a row sorted by the number v.
func SortNumber(v float64) SortValue { return SortValue{kind: sortValueNumber, number: v} }

// SortTime is the value of a row sorted by the time t, in UTC.
func SortTime(t time.Time) SortValue { return SortValue{kind: sortValueTime, at: t.UTC()} }

// SortWord is the value of a row sorted by the source's word w. An empty word
// is no value.
func SortWord(w string) SortValue {
	if w == "" {
		return SortValue{}
	}
	return SortValue{kind: sortValueWord, word: w}
}

// IsNone reports whether the source has no value for the row.
func (v SortValue) IsNone() bool { return v.kind == sortValueNone }

// Number returns the number v holds, and whether it holds one.
func (v SortValue) Number() (float64, bool) { return v.number, v.kind == sortValueNumber }

// Time returns the time v holds, in UTC, and whether it holds one.
func (v SortValue) Time() (time.Time, bool) { return v.at, v.kind == sortValueTime }

// Word returns the source's word v holds, and whether it holds one.
func (v SortValue) Word() (string, bool) { return v.word, v.kind == sortValueWord }

// String is v for the detail of a contract error.
func (v SortValue) String() string {
	switch v.kind {
	case sortValueNumber:
		return floatText(v.number)
	case sortValueTime:
		return v.at.Format(time.RFC3339Nano)
	case sortValueWord:
		return fmt.Sprintf("%q", v.word)
	}
	return "no value"
}

// compare orders v and w, two values of one kind: numbers by size, times by
// time and words by their bytes, as the source sorts them, with no folding of
// case and no collation. Only values equal exactly are equal: a tolerance would
// call two near values one, and refuse a right page for its distances.
func (v SortValue) compare(w SortValue) int {
	switch v.kind {
	case sortValueNumber:
		return cmp.Compare(v.number, w.number)
	case sortValueTime:
		return v.at.Compare(w.at)
	}
	return strings.Compare(v.word, w.word)
}

// verifySorted reports whether rows are in the order by, an order other than
// distance, in the direction d. value gives what each row was sorted by, and
// distance its distance:
//
//   - rows with a value stand in the direction d;
//   - rows with none stand after every row with one, in both directions, and
//     nothing more is asked of them;
//   - rows of one value stand nearest first, by verifyDistanceOrder's rule;
//   - values of two kinds on one page are a breach.
//
// It needs no more than each row and the next: once a row has no value, any
// later row with one is a breach.
func verifySorted[T any](rows []T, by string, d SortDirection, distance func(T) float64, value func(T) SortValue) error {
	for i := 1; i < len(rows); i++ {
		a, b := value(rows[i-1]), value(rows[i])
		if b.IsNone() {
			continue
		}
		if a.IsNone() {
			return breach("row %d has no value to sort by %s, and row %d after it has one: %s", i-1, by, i, b)
		}
		if a.kind != b.kind {
			return breach("rows %d and %d were sorted by %s, and their values are of two kinds: %s and %s", i-1, i, by, a, b)
		}
		c := a.compare(b)
		if d == SortDescending {
			c = -c
		}
		if c > 0 {
			return breach("rows %d and %d are not in %s order of %s: %s before %s", i-1, i, d, by, a, b)
		}
		if c == 0 {
			if err := verifyNextDistance(i, distance(rows[i-1]), distance(rows[i]), SortAscending); err != nil {
				return err
			}
		}
	}
	return nil
}

// noSortValueFound reports whether the source has a value for no row of a whole
// search by an order other than distance, judged from rows, the page of index
// page as the source returned it: rows with no value stand last, so the first
// row of the first page says it. A page with no row, and any later page, say
// nothing of the whole search.
func noSortValueFound[T any](page int, rows []T, value func(T) SortValue) bool {
	return page == 0 && len(rows) > 0 && value(rows[0]).IsNone()
}
