package scenarios

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"time"
)

// rowRule reports what is wrong with one row, or nil.
type rowRule func(row map[string]any) error

// order reports what is wrong with the order of the rows, or nil. A nil
// order accepts any.
type order func(rows []map[string]any) error

// The orders the scenarios ask for.
var (
	anyOrder   order // any order
	byDistance = rising("distance_ly")
)

// eachRow returns a Check that requires every row of the result's stations
// list to pass every rule, and the rows to be in the order o.
func eachRow(o order, rules ...rowRule) func(map[string]any) error {
	return eachRowOf(stationRows, o, rules...)
}

// eachBody is eachRow for the result's bodies list.
func eachBody(o order, rules ...rowRule) func(map[string]any) error {
	return eachRowOf(bodyRows, o, rules...)
}

// eachSystem is eachRow for the result's systems list.
func eachSystem(o order, rules ...rowRule) func(map[string]any) error {
	return eachRowOf(systemRows, o, rules...)
}

// eachStar is eachRow for the result's stars list.
func eachStar(o order, rules ...rowRule) func(map[string]any) error {
	return eachRowOf(starRows, o, rules...)
}

// eachRowOf returns a Check that requires every row of the result's list of
// rows under key to pass every rule, and the rows to be in the order o.
func eachRowOf(key string, o order, rules ...rowRule) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		for i, row := range rows {
			for _, rule := range rules {
				if err := rule(row); err != nil {
					return fmt.Errorf("row %d (%v): %w", i, row["name"], err)
				}
			}
		}
		if o != nil {
			return o(rows)
		}
		return nil
	}
}

// all returns a Check that requires every one of checks to pass.
func all(checks ...func(map[string]any) error) func(map[string]any) error {
	return func(result map[string]any) error {
		for _, c := range checks {
			if err := c(result); err != nil {
				return err
			}
		}
		return nil
	}
}

// resultIs returns a Check that requires the result's own field, outside
// the rows, to equal want.
func resultIs(field string, want any) func(map[string]any) error {
	return resultPasses(fieldIs(field, want))
}

// resultNear returns a Check that requires the result's own numeric field to
// be within tolerance of want, either way.
func resultNear(field string, want, tolerance float64) func(map[string]any) error {
	return resultPasses(near(field, want, tolerance))
}

// resultLacks returns a Check that requires the result to have no field of
// that name.
func resultLacks(field string) func(map[string]any) error {
	return resultPasses(fieldAbsent(field))
}

// resultHas returns a Check that requires the result's own field to be an
// object that passes every one of tests, as the ship of an answer must have
// the right name, ident and type.
func resultHas(field string, tests ...entryTest) func(map[string]any) error {
	return func(result map[string]any) error {
		raw, ok := result[field]
		if !ok {
			return fmt.Errorf("the result has no %s", field)
		}
		obj, ok := raw.(map[string]any)
		if !ok {
			return fmt.Errorf("the result's %s is %T, want an object", field, raw)
		}
		if err := passes(obj, tests); err != nil {
			return fmt.Errorf("the result's %s: %w", field, err)
		}
		return nil
	}
}

// resultPasses returns a Check that applies rule to the result's own fields,
// outside any rows, as if the result were one row.
func resultPasses(rule rowRule) func(map[string]any) error {
	return func(result map[string]any) error {
		if err := rule(result); err != nil {
			return fmt.Errorf("the result %w", err)
		}
		return nil
	}
}

// rowsUnder returns the result's list of rows under key. A correct answer
// always has one, empty when nothing matched.
func rowsUnder(result map[string]any, key string) ([]map[string]any, error) {
	raw, ok := result[key]
	if !ok {
		return nil, fmt.Errorf("the result has no %s list", key)
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("%s is %T, want a list", key, raw)
	}
	rows := make([]map[string]any, len(list))
	for i, v := range list {
		row, ok := v.(map[string]any)
		if !ok {
			return nil, fmt.Errorf("row %d is %T, want an object", i, v)
		}
		rows[i] = row
	}
	return rows, nil
}

// rising requires the rows in rising order of the numeric field: each no
// more than the next.
func rising(field string) order {
	return inOrder(field, "rising", func(a, b float64) bool { return a <= b })
}

// falling requires the rows in falling order of the numeric field: each no
// less than the next.
func falling(field string) order {
	return inOrder(field, "falling", func(a, b float64) bool { return a >= b })
}

// fallingThenWithout requires the rows in falling order of the numeric field,
// and every row without the field to stand after all rows that have it. The
// first row must have it: with none, the rows would stand in no order at all.
// A row may be above one before it by up to allowance, held against the lowest
// of those before it, so that rows cannot climb step by step.
func fallingThenWithout(field string, allowance float64) order {
	return func(rows []map[string]any) error {
		lowest, without := math.Inf(1), -1
		for i, row := range rows {
			if _, ok := row[field]; !ok {
				if i == 0 {
					return fmt.Errorf("row 0 has no %s", field)
				}
				if without < 0 {
					without = i
				}
				continue
			}
			v, err := number(row, field)
			if err != nil {
				return fmt.Errorf("row %d: %w", i, err)
			}
			if without >= 0 {
				return fmt.Errorf("row %d has a %s and row %d before it has none", i, field, without)
			}
			if v > lowest+allowance {
				return fmt.Errorf("row %d has a %s of %v, above the %v of a row before it", i, field, v, lowest)
			}
			lowest = min(lowest, v)
		}
		return nil
	}
}

// inOrder requires ok to hold for the field of every row and the next.
func inOrder(field, name string, ok func(a, b float64) bool) order {
	return func(rows []map[string]any) error {
		for i := 1; i < len(rows); i++ {
			a, err := number(rows[i-1], field)
			if err != nil {
				return fmt.Errorf("row %d: %w", i-1, err)
			}
			b, err := number(rows[i], field)
			if err != nil {
				return fmt.Errorf("row %d: %w", i, err)
			}
			if !ok(a, b) {
				return fmt.Errorf("rows %d and %d are not in %s order of %s: %v before %v", i-1, i, name, field, a, b)
			}
		}
		return nil
	}
}

// fieldIs requires the row's field to equal want.
func fieldIs(field string, want any) rowRule {
	return func(row map[string]any) error {
		got, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s, want %v", field, want)
		}
		if got != want {
			return fmt.Errorf("%s is %v, want %v", field, got, want)
		}
		return nil
	}
}

// fieldIsText requires the row's field to be a text equal to want, without
// regard to capitals.
func fieldIsText(field, want string) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s, want %q", field, want)
		}
		if s, ok := raw.(string); !ok || !strings.EqualFold(s, want) {
			return fmt.Errorf("%s is %v, want %q in any capitals", field, raw, want)
		}
		return nil
	}
}

// fieldIsOneOf requires the row's field to equal one of wants, as a body's
// volcanism must be one of the strengths asked for.
func fieldIsOneOf(field string, wants ...any) rowRule {
	return func(row map[string]any) error {
		got, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s, want one of %v", field, wants)
		}
		if !slices.Contains(wants, got) {
			return fmt.Errorf("%s is %v, want one of %v", field, got, wants)
		}
		return nil
	}
}

// fieldIsNot requires the row's field to differ from unwanted.
func fieldIsNot(field string, unwanted any) rowRule {
	return func(row map[string]any) error {
		if got, ok := row[field]; ok && got == unwanted {
			return fmt.Errorf("%s is %v", field, got)
		}
		return nil
	}
}

// atMost requires the row's numeric field to be no more than limit.
func atMost(field string, limit float64) rowRule {
	return func(row map[string]any) error {
		v, err := number(row, field)
		if err != nil {
			return err
		}
		if v > limit {
			return fmt.Errorf("%s is %v, above %v", field, v, limit)
		}
		return nil
	}
}

// fieldsAgree requires the row to have both numeric fields, and them to be
// equal, as what a row was sorted by is the figure the row shows.
func fieldsAgree(field, other string) rowRule {
	return func(row map[string]any) error {
		a, err := number(row, field)
		if err != nil {
			return err
		}
		b, err := number(row, other)
		if err != nil {
			return err
		}
		if a != b {
			return fmt.Errorf("%s is %v and %s is %v, want them equal", field, a, other, b)
		}
		return nil
	}
}

// near requires the row's numeric field to be within tolerance of want,
// either way.
func near(field string, want, tolerance float64) rowRule {
	return func(row map[string]any) error {
		v, err := number(row, field)
		if err != nil {
			return err
		}
		// Written so that a NaN, which is near nothing, fails.
		if !(math.Abs(v-want) <= tolerance) {
			return fmt.Errorf("%s is %v, more than %v from %v", field, v, tolerance, want)
		}
		return nil
	}
}

// fieldAbsent requires the row to have no field of that name.
func fieldAbsent(field string) rowRule {
	return func(row map[string]any) error {
		if got, ok := row[field]; ok {
			return fmt.Errorf("has %s %v, want none", field, got)
		}
		return nil
	}
}

// fieldHasText requires the row's field to be a text that is not empty.
func fieldHasText(field string) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s", field)
		}
		if s, ok := raw.(string); !ok || s == "" {
			return fmt.Errorf("%s is %v, want a text that is not empty", field, raw)
		}
		return nil
	}
}

// fieldStartsWith requires the row's field to be a text that starts with
// prefix, as a note whose first words carry a count.
func fieldStartsWith(field, prefix string) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s, want a text that starts %q", field, prefix)
		}
		if s, ok := raw.(string); !ok || !strings.HasPrefix(s, prefix) {
			return fmt.Errorf("%s is %v, want a text that starts %q", field, raw, prefix)
		}
		return nil
	}
}

// fieldHolds requires the row's field to be a text that holds want, as a
// text of a bundled table that names a kind of activity.
func fieldHolds(field, want string) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s, want a text that holds %q", field, want)
		}
		if s, ok := raw.(string); !ok || !strings.Contains(s, want) {
			return fmt.Errorf("%s is %v, want a text that holds %q", field, raw, want)
		}
		return nil
	}
}

// noGradeMarked requires the five grades of an entry of a plan from nothing
// to grade 5 to be marked rank_must_rise_first false: the plan's own rolls
// raise the rank to each.
var noGradeMarked = listFieldsAre("grades", "rank_must_rise_first", false, false, false, false, false)

// atLeast requires the row's numeric field to be no less than limit.
func atLeast(field string, limit float64) rowRule {
	return func(row map[string]any) error {
		v, err := number(row, field)
		if err != nil {
			return err
		}
		if v < limit {
			return fmt.Errorf("%s is %v, below %v", field, v, limit)
		}
		return nil
	}
}

// listHas requires the row's list field to contain want.
func listHas(field, want string) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s list", field)
		}
		list, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("%s is %T, want a list", field, raw)
		}
		if !slices.Contains(list, any(want)) {
			return fmt.Errorf("%s %v lacks %s", field, list, want)
		}
		return nil
	}
}

// listHasOneOf requires the row's list field to contain at least one of
// wants, each compared as it is written: a word written otherwise is none of
// them.
func listHasOneOf(field string, wants ...string) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s list", field)
		}
		list, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("%s is %T, want a list", field, raw)
		}
		for _, want := range wants {
			if slices.Contains(list, any(want)) {
				return nil
			}
		}
		return fmt.Errorf("%s %v holds none of %v", field, list, wants)
	}
}

// listHasEntry requires the row's list field to hold one object whose fields
// include every field of want, with the same values: a module's name, class
// and rating must all be on the one entry. Numbers in want are float64, as
// JSON decodes them.
func listHasEntry(field string, want map[string]any) rowRule {
	return listHasEntryThat(field, fieldsAre(want))
}

// entryTest reports what is wrong with one entry of a list, or nil when it
// is the entry sought.
type entryTest func(entry map[string]any) error

// listHasEntryThat requires the row's list field to hold one object that
// passes every one of tests: all of them on the one entry.
func listHasEntryThat(field string, tests ...entryTest) rowRule {
	return func(row map[string]any) error {
		return hasEntry(row, field, tests)
	}
}

// holding is an entryTest that requires the entry's own list field to hold
// one object that passes every one of tests, as a ring must hold a hotspot.
func holding(field string, tests ...entryTest) entryTest {
	return func(entry map[string]any) error {
		return hasEntry(entry, field, tests)
	}
}

// hasEntry reports what keeps obj's list field from holding one object that
// passes every one of tests, or nil when it holds one.
func hasEntry(obj map[string]any, field string, tests []entryTest) error {
	raw, ok := obj[field]
	if !ok {
		return fmt.Errorf("has no %s list", field)
	}
	list, ok := raw.([]any)
	if !ok {
		return fmt.Errorf("%s is %T, want a list", field, raw)
	}
	var why []error
	for _, v := range list {
		entry, ok := v.(map[string]any)
		if !ok {
			return fmt.Errorf("an entry of %s is %T, want an object", field, v)
		}
		err := passes(entry, tests)
		if err == nil {
			return nil
		}
		why = append(why, err)
	}
	if len(why) == 0 {
		return fmt.Errorf("%s is empty", field)
	}
	return fmt.Errorf("no entry of %s %v passes: %w", field, list, errors.Join(why...))
}

// passes reports the first of tests that entry fails, or nil.
func passes(entry map[string]any, tests []entryTest) error {
	for _, test := range tests {
		if err := test(entry); err != nil {
			return err
		}
	}
	return nil
}

// fieldsAre is an entryTest that requires the entry to have every field of
// want, each with the same value.
func fieldsAre(want map[string]any) entryTest {
	return func(entry map[string]any) error {
		for k, w := range want {
			if got, ok := entry[k]; !ok || got != w {
				return fmt.Errorf("%v has not %s %v", entry, k, w)
			}
		}
		return nil
	}
}

// fieldsAreExactly is an entryTest that requires the entry to have every field
// of want, each with the same value, and no other field.
func fieldsAreExactly(want map[string]any) entryTest {
	return func(entry map[string]any) error {
		if !reflect.DeepEqual(entry, want) {
			return fmt.Errorf("it is %v, want exactly %v", entry, want)
		}
		return nil
	}
}

// shipIsTypeAndIDAlone returns a Check that requires the result's ship to be
// exactly a type and an id: neither its name nor its ident, which are personal
// values, nor anything else.
func shipIsTypeAndIDAlone(shipType string, id float64) func(map[string]any) error {
	return resultHas("ship", fieldsAreExactly(map[string]any{"type": shipType, "id": id}))
}

// either is an entryTest that requires the entry to pass at least one of
// tests, as a faction is in a state through its main state or through one
// of its active states.
func either(tests ...entryTest) entryTest {
	return func(entry map[string]any) error {
		var why []error
		for _, test := range tests {
			err := test(entry)
			if err == nil {
				return nil
			}
			why = append(why, err)
		}
		return fmt.Errorf("%v passes none of %d tests: %w", entry, len(tests), errors.Join(why...))
	}
}

// entryListHas is an entryTest that requires the entry's own list field to
// contain want.
func entryListHas(field, want string) entryTest {
	return entryTest(listHas(field, want))
}

// numberAtLeast is an entryTest that requires the entry's numeric field to
// be no less than limit.
func numberAtLeast(field string, limit float64) entryTest {
	return entryTest(atLeast(field, limit))
}

// numberAtMost is an entryTest that requires the entry's numeric field to
// be no more than limit.
func numberAtMost(field string, limit float64) entryTest {
	return entryTest(atMost(field, limit))
}

// number returns the row's field as a number, as JSON decodes one.
func number(row map[string]any, field string) (float64, error) {
	raw, ok := row[field]
	if !ok {
		return 0, fmt.Errorf("has no %s", field)
	}
	v, ok := raw.(float64)
	if !ok {
		return 0, fmt.Errorf("%s is %T, want a number", field, raw)
	}
	return v, nil
}

// rowFieldsAre returns a Check that requires the result's list of rows under
// key to hold exactly as many rows as want, each with its field equal to
// the value of want at its place: the rows a state scenario's folder gives,
// in order.
func rowFieldsAre(key, field string, want ...any) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		got := make([]any, len(rows))
		same := len(rows) == len(want)
		for i, row := range rows {
			got[i] = row[field]
			same = same && reflect.DeepEqual(got[i], want[i])
		}
		if !same {
			return fmt.Errorf("the %s of the result's %s are %v, want %v", field, key, got, want)
		}
		return nil
	}
}

// rowCount returns a Check that requires the result's list of rows under
// key to hold exactly n rows, whatever they are.
func rowCount(key string, n int) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		if len(rows) != n {
			return fmt.Errorf("the result's %s has %d rows, want %d", key, len(rows), n)
		}
		return nil
	}
}

// rowCountAtMost returns a Check that requires the result's list of rows under
// key to hold no more than n rows, whatever they are; none is right.
func rowCountAtMost(key string, n int) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		if len(rows) > n {
			return fmt.Errorf("the result's %s has %d rows, want at most %d", key, len(rows), n)
		}
		return nil
	}
}

// resultGives returns a Check that requires the result to have a field of
// that name, whatever its value, as a time the clock moves.
func resultGives(field string) func(map[string]any) error {
	return func(result map[string]any) error {
		if _, ok := result[field]; !ok {
			return fmt.Errorf("the result has no %s", field)
		}
		return nil
	}
}

// eachEntry requires the row's list field to hold at least one entry, and
// every entry to pass every one of rules, as each rare good of a row must
// have a name, a price and a supply.
func eachEntry(field string, rules ...rowRule) rowRule {
	return func(row map[string]any) error {
		if err := listNotEmpty(field)(row); err != nil {
			return err
		}
		for i, v := range row[field].([]any) {
			entry, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("entry %d of %s is %T, want an object", i, field, v)
			}
			if err := passes(entry, asEntryTests(rules)); err != nil {
				return fmt.Errorf("entry %d of %s: %w", i, field, err)
			}
		}
		return nil
	}
}

// listNotEmpty requires the row's list field to hold at least one entry.
func listNotEmpty(field string) rowRule {
	return func(row map[string]any) error {
		list, ok := row[field].([]any)
		if !ok {
			return fmt.Errorf("%s is %T, want a list", field, row[field])
		}
		if len(list) == 0 {
			return fmt.Errorf("%s is empty", field)
		}
		return nil
	}
}

// above requires the row's numeric field to be more than limit.
func above(field string, limit float64) rowRule {
	return func(row map[string]any) error {
		v, err := number(row, field)
		if err != nil {
			return err
		}
		if !(v > limit) {
			return fmt.Errorf("%s is %v, not above %v", field, v, limit)
		}
		return nil
	}
}

// someRowOf returns a Check that requires at least one row of the result's
// list of rows under key to pass every rule.
func someRowOf(key string, rules ...rowRule) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		var why []error
		for _, row := range rows {
			err := passes(row, asEntryTests(rules))
			if err == nil {
				return nil
			}
			why = append(why, err)
		}
		return fmt.Errorf("no row of the result's %s passes: %w", key, errors.Join(why...))
	}
}

// asEntryTests turns row rules into entry tests, which have the same form.
func asEntryTests(rules []rowRule) []entryTest {
	out := make([]entryTest, len(rules))
	for i, r := range rules {
		out[i] = entryTest(r)
	}
	return out
}

// objectFieldsAre requires the row's field to be an object that has every
// field of want, each with the same value, as an entry's starts_at.
func objectFieldsAre(field string, want map[string]any) rowRule {
	return func(row map[string]any) error {
		obj, ok := row[field].(map[string]any)
		if !ok {
			return fmt.Errorf("%s is %T, want an object", field, row[field])
		}
		if err := fieldsAre(want)(obj); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
		return nil
	}
}

// objectPasses requires the row's field to be an object that passes every one
// of tests, as a system's matching station must have a large pad.
func objectPasses(field string, tests ...entryTest) rowRule {
	return func(row map[string]any) error {
		obj, ok := row[field].(map[string]any)
		if !ok {
			return fmt.Errorf("%s is %T, want an object", field, row[field])
		}
		if err := passes(obj, tests); err != nil {
			return fmt.Errorf("%s: %w", field, err)
		}
		return nil
	}
}

// listFieldsAre requires the row's list field to hold exactly as many
// objects as want, each with its field equal to the value of want at its
// place, as the rolls of an entry's grades.
func listFieldsAre(list, field string, want ...any) rowRule {
	return func(row map[string]any) error {
		rows, err := rowsUnder(row, list)
		if err != nil {
			return err
		}
		got := make([]any, len(rows))
		same := len(rows) == len(want)
		for i, r := range rows {
			got[i] = r[field]
			same = same && reflect.DeepEqual(got[i], want[i])
		}
		if !same {
			return fmt.Errorf("the %s of %s are %v, want %v", field, list, got, want)
		}
		return nil
	}
}

// firstRowOf returns a Check that requires the result's list of rows under
// key to have a first row, and that row to pass every rule: the best option
// of a trade.
func firstRowOf(key string, rules ...rowRule) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		if len(rows) == 0 {
			return fmt.Errorf("the result's %s is empty", key)
		}
		if err := passes(rows[0], asEntryTests(rules)); err != nil {
			return fmt.Errorf("the first row of the result's %s: %w", key, err)
		}
		return nil
	}
}

// objectFieldIsNoneOf requires the row's field, when it is an object, to have
// a key whose value is none of unwanted, as no option of a trade may pay with
// a material that cannot pay.
func objectFieldIsNoneOf(field, key string, unwanted ...any) rowRule {
	return func(row map[string]any) error {
		obj, ok := row[field].(map[string]any)
		if !ok {
			return fmt.Errorf("%s is %T, want an object", field, row[field])
		}
		if got, ok := obj[key]; !ok || slices.Contains(unwanted, got) {
			return fmt.Errorf("%s.%s is %v, want one not of %v", field, key, got, unwanted)
		}
		return nil
	}
}

// shortfallIsNeedLessHeld requires a row of a plan's materials to have a
// shortfall of its need less what is held, or 0 when that is below 0.
func shortfallIsNeedLessHeld(row map[string]any) error {
	need, err := number(row, "need")
	if err != nil {
		return err
	}
	held, err := number(row, "held")
	if err != nil {
		return err
	}
	short, err := number(row, "shortfall")
	if err != nil {
		return err
	}
	if want := math.Max(need-held, 0); short != want {
		return fmt.Errorf("shortfall is %v, want %v less %v: %v", short, need, held, want)
	}
	return nil
}

// cycleIsAWeek is a Check that requires an answer of powerplay_status to
// give its weekly cycle as the server's rule makes it, whatever the day it
// is asked: cycle_started a Thursday at 07:00:00 UTC, and cycle_ends seven
// days after it.
func cycleIsAWeek(result map[string]any) error {
	if field, ok := cycleWeek(result); !ok {
		return fmt.Errorf("the result's %s is not of a week from a Thursday at 07:00:00 UTC: %v to %v", field, result["cycle_started"], result["cycle_ends"])
	}
	return nil
}

// cycleWeek reports whether cycle_started is a time, in RFC 3339 and in UTC,
// on a Thursday at 07:00:00, and cycle_ends one of seven days after it; when
// not, it names the field that is not.
func cycleWeek(result map[string]any) (field string, ok bool) {
	start, ok := utcTime(result["cycle_started"])
	if !ok || start.Weekday() != time.Thursday || start.Hour() != 7 || start.Minute() != 0 || start.Second() != 0 || start.Nanosecond() != 0 {
		return "cycle_started", false
	}
	end, ok := utcTime(result["cycle_ends"])
	if !ok || !end.Equal(start.AddDate(0, 0, 7)) {
		return "cycle_ends", false
	}
	return "", true
}

// notBefore requires the row's field to be a time in RFC 3339, in UTC, at or
// after earliest.
func notBefore(field string, earliest time.Time) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s", field)
		}
		t, ok := utcTime(raw)
		if !ok {
			return fmt.Errorf("%s is %v, want a time in RFC 3339 in UTC", field, raw)
		}
		if t.Before(earliest) {
			return fmt.Errorf("%s is %v, before %s", field, raw, earliest.Format(time.RFC3339))
		}
		return nil
	}
}

// bodyOnlyOnASurface requires a station row to have no body unless its
// planetary is true: find_stations names the body of a station on a
// planet's surface alone.
func bodyOnlyOnASurface(row map[string]any) error {
	body, ok := row["body"]
	if !ok {
		return nil
	}
	if row["planetary"] != true {
		return fmt.Errorf("has body %v, and planetary is %v, want true", body, row["planetary"])
	}
	return nil
}

// utcTime returns v as a time when it is a text in RFC 3339 that names UTC.
func utcTime(v any) (time.Time, bool) {
	s, ok := v.(string)
	if !ok {
		return time.Time{}, false
	}
	t, err := time.Parse(time.RFC3339, s)
	if err != nil || !strings.HasSuffix(s, "Z") {
		return time.Time{}, false
	}
	return t, true
}

// listedInNotKnown returns a Check that requires the result's not_known to
// be a list of parts that names each of parts.
func listedInNotKnown(parts ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		listed, ok := notKnownParts(result)
		if !ok {
			return fmt.Errorf("the result's not_known is %v, want a list of parts", result["not_known"])
		}
		for _, p := range parts {
			if !listed[p] {
				return fmt.Errorf("the result's not_known does not list %s", p)
			}
		}
		return nil
	}
}

// notListed returns a Check that requires the result's not_known to be a
// list of parts that names none of parts: a part absent from the game's line
// is not one that is not known.
func notListed(parts ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		listed, ok := notKnownParts(result)
		if !ok {
			return fmt.Errorf("the result's not_known is %v, want a list of parts", result["not_known"])
		}
		for _, p := range parts {
			if listed[p] {
				return fmt.Errorf("the result's not_known lists %s", p)
			}
		}
		return nil
	}
}

// expiresUnlessExpired requires a row of current_system_signals that is not
// marked expired to give the time it expires.
func expiresUnlessExpired(row map[string]any) error {
	if row["expired"] == true {
		return nil
	}
	return fieldHasText("expires_at")(row)
}

// noTextHolds returns a Check that requires no text anywhere in the result,
// in a property, a row or a list at any depth, to hold any of unwanted: an
// answer never shows a carrier's name, nor a signal of another system.
func noTextHolds(unwanted ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		return textsHoldNone(result, unwanted)
	}
}

// textsHoldNone reports a text of v, at any depth, that holds one of
// unwanted.
func textsHoldNone(v any, unwanted []string) error {
	switch v := v.(type) {
	case string:
		for _, u := range unwanted {
			if strings.Contains(v, u) {
				return fmt.Errorf("the result holds %q in %q", u, v)
			}
		}
	case map[string]any:
		for _, x := range v {
			if err := textsHoldNone(x, unwanted); err != nil {
				return err
			}
		}
	case []any:
		for _, x := range v {
			if err := textsHoldNone(x, unwanted); err != nil {
				return err
			}
		}
	}
	return nil
}

// rowsExactly returns a Check that requires the result's list of rows under
// key to hold exactly as many rows as want, in order, and each row to hold,
// of fields, exactly the fields its want names, each with the value it
// gives: a field of fields its want does not name is absent from the row.
// A field outside fields, such as a time, is not looked at.
func rowsExactly(key string, fields []string, want ...map[string]any) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		if len(rows) != len(want) {
			return fmt.Errorf("the result's %s has %d rows, want %d: %v", key, len(rows), len(want), rows)
		}
		for i, row := range rows {
			for _, f := range fields {
				w, wanted := want[i][f]
				got, given := row[f]
				switch {
				case wanted && !given:
					return fmt.Errorf("row %d of the result's %s has no %s, want %v", i, key, f, w)
				case !wanted && given:
					return fmt.Errorf("row %d of the result's %s has %s %v, want none", i, key, f, got)
				case wanted && !reflect.DeepEqual(got, w):
					return fmt.Errorf("row %d of the result's %s has %s %v, want %v", i, key, f, got, w)
				}
			}
		}
		return nil
	}
}

// notKnownIsExactly returns a Check that requires the result's not_known to
// be a list of parts that names each of parts and no other.
func notKnownIsExactly(parts ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		listed, ok := notKnownParts(result)
		if !ok {
			return fmt.Errorf("the result's not_known is %v, want a list of parts", result["not_known"])
		}
		want := map[string]bool{}
		for _, p := range parts {
			want[p] = true
		}
		if !reflect.DeepEqual(listed, want) {
			return fmt.Errorf("the result's not_known lists %v, want exactly %v", slices.Sorted(maps.Keys(listed)), parts)
		}
		return nil
	}
}

// scannedIsShownPlusDropped returns a Check that requires an answer whose
// rows are under key, systems with factions_absent or stations with
// carrier_docking_access, to say how many rows of Spansh's answer its page
// looked at and left out: <key>_scanned is the number of rows shown plus
// <key>_dropped, and at most limit, the most rows a page of Spansh's answer
// holds.
func scannedIsShownPlusDropped(key string, limit int) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		scanned, err := number(result, key+"_scanned")
		if err != nil {
			return fmt.Errorf("the result %w", err)
		}
		dropped, err := number(result, key+"_dropped")
		if err != nil {
			return fmt.Errorf("the result %w", err)
		}
		if scanned != float64(len(rows))+dropped {
			return fmt.Errorf("%s_scanned is %v, and the page shows %d rows and left out %v", key, scanned, len(rows), dropped)
		}
		if scanned > float64(limit) {
			return fmt.Errorf("%s_scanned is %v, above the %d rows of a page", key, scanned, limit)
		}
		return nil
	}
}

// carrierAccessIsOneOf requires a fleet carrier's row to give one of accesses
// in carrier_docking_access, and in carrier_record_updated_at a time in RFC
// 3339, in UTC; and a row of any other kind to have neither field.
func carrierAccessIsOneOf(accesses ...any) rowRule {
	const access, updated = "carrier_docking_access", "carrier_record_updated_at"
	return func(row map[string]any) error {
		if row["kind"] != "fleet_carrier" {
			return errors.Join(fieldAbsent(access)(row), fieldAbsent(updated)(row))
		}
		if err := fieldIsOneOf(access, accesses...)(row); err != nil {
			return err
		}
		return notBefore(updated, time.Time{})(row)
	}
}

// everyFactionOf returns a Check that requires an answer of system_factions
// to list the factions of system: the answer names it; it lists at least one
// faction, each with a name and an influence_percent from 0 to 100; exactly
// one is marked controls_system, and its name is the answer's
// controlling_faction; and updated_at has text. It asserts no name, count or
// share, which change from day to day.
func everyFactionOf(system string) func(map[string]any) error {
	return all(
		resultIs("system", system),
		resultPasses(listNotEmpty(factionRows)),
		eachRowOf(factionRows, anyOrder, fieldHasText("name"), atLeast("influence_percent", 0), atMost("influence_percent", 100)),
		oneControllingFaction,
		resultPasses(fieldHasText("updated_at")),
	)
}

// oneControllingFaction requires exactly one faction of an answer of
// system_factions to be marked controls_system, and its name to be the
// answer's controlling_faction.
func oneControllingFaction(result map[string]any) error {
	rows, err := rowsUnder(result, factionRows)
	if err != nil {
		return err
	}
	var controls []any
	for _, row := range rows {
		if row["controls_system"] == true {
			controls = append(controls, row["name"])
		}
	}
	if len(controls) != 1 {
		return fmt.Errorf("%d factions are marked controls_system, want exactly one: %v", len(controls), controls)
	}
	if want, ok := result["controlling_faction"].(string); !ok || controls[0] != want {
		return fmt.Errorf("the faction marked controls_system is %v, and the result's controlling_faction is %v", controls[0], result["controlling_faction"])
	}
	return nil
}

// roleByTheRule returns a system row's role for a pilot pledged to power, by
// the rule search.SystemInfo.RoleFor holds, stated here again because this
// package imports no project package; TestScenarios, which holds the real
// server's answers to the checks, keeps the two together. A system in the
// unoccupied state is acquisition when its list of Powers holds power, and
// has no role otherwise, whatever controlling Power Spansh names for it; any
// other system is reinforcement when power controls it and undermining when
// another Power does; a system no Power controls has none. Powers are
// compared exactly. It returns "" for no role.
func roleByTheRule(row map[string]any, power string) string {
	state, _ := row["power_state"].(string)
	controller, _ := row["controlling_power"].(string)
	switch {
	case state == "unoccupied":
		powers, _ := row["powers"].([]any)
		if slices.Contains(powers, any(power)) {
			return "acquisition"
		}
		return ""
	case controller == power:
		return "reinforcement"
	case controller != "":
		return "undermining"
	}
	return ""
}

// roleFollowsTheRule requires the row's pledge_role to be the role the rule
// gives the row's own properties for power, and to be absent when the rule
// gives none.
func roleFollowsTheRule(power string) rowRule {
	return func(row map[string]any) error {
		want := roleByTheRule(row, power)
		got, ok := row["pledge_role"]
		switch {
		case want == "" && ok:
			return fmt.Errorf("has pledge_role %v, and the rule gives it none for %s", got, power)
		case want != "" && got != want:
			return fmt.Errorf("pledge_role is %v, and the rule gives %s for %s", got, want, power)
		}
		return nil
	}
}

// pledgedPowerGiven requires the answer to say that its role's Power is the
// one the game's journal says the player is pledged to, name it power, and
// give the time the journal last said anything of the pledge.
func pledgedPowerGiven(power string) func(map[string]any) error {
	return all(
		resultIs("role_power", power),
		resultIs("role_power_is_pledged_power", true),
		resultPasses(fieldHasText("pledge_as_of")),
	)
}

// rolePowerNamed requires the answer to name its role's Power power, and to
// say nothing of the journal: the call named it.
func rolePowerNamed(power string) func(map[string]any) error {
	return all(
		resultIs("role_power", power),
		resultLacks("role_power_is_pledged_power"),
		resultLacks("pledge_as_of"),
	)
}

// matchingStationGiven requires a row of a search that asks something of a
// station, as station_service does, to name the station that meets it, the one
// nearest the arrival star of those that do: an object with a name, a distance
// from the arrival star of at least 0 and a largest pad of the four values the
// server writes, and a count of matching stations of at least 1.
func matchingStationGiven(row map[string]any) error {
	raw, ok := row["matching_station"]
	if !ok {
		return fmt.Errorf("has no matching_station")
	}
	station, ok := raw.(map[string]any)
	if !ok {
		return fmt.Errorf("matching_station is %T, want an object", raw)
	}
	if err := passes(station, asEntryTests([]rowRule{
		fieldHasText("name"),
		atLeast("arrival_ls", 0),
		fieldIsOneOf("largest_pad", "small", "medium", "large", "unknown"),
	})); err != nil {
		return fmt.Errorf("matching_station %v: %w", station, err)
	}
	return atLeast("matching_stations", 1)(row)
}

// rowOf returns a Check that requires the result's list of rows under key to
// have a row at place i, counted from 0, and that row to pass every rule:
// the premium recipe of a kind of synthesis.
func rowOf(key string, i int, rules ...rowRule) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		if i < 0 || i >= len(rows) {
			return fmt.Errorf("the result's %s has %d rows, want a row %d", key, len(rows), i)
		}
		if err := passes(rows[i], asEntryTests(rules)); err != nil {
			return fmt.Errorf("row %d of the result's %s: %w", i, key, err)
		}
		return nil
	}
}

// textOnlyInRows returns a Check that requires field to be a text that is
// not empty in the rows of the result's list under key at the places at,
// counted from 0, and absent from every other row: a recipe in doubt gives
// why, and no other recipe does.
func textOnlyInRows(key, field string, at ...int) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		for i, row := range rows {
			if slices.Contains(at, i) {
				if err := fieldHasText(field)(row); err != nil {
					return fmt.Errorf("row %d of the result's %s %w", i, key, err)
				}
				continue
			}
			if v, ok := row[field]; ok {
				return fmt.Errorf("row %d of the result's %s has %s %v, want none", i, key, field, v)
			}
		}
		for _, i := range at {
			if i < 0 || i >= len(rows) {
				return fmt.Errorf("the result's %s has %d rows, want a row %d with %s", key, len(rows), i, field)
			}
		}
		return nil
	}
}

// onlyIngredientsMissing returns a Check that requires no ingredient of any
// recipe of an answer of synthesis to have missing but one named one of
// names: what one making lacks is only what the player does not hold enough
// of.
func onlyIngredientsMissing(names ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, recipeRows)
		if err != nil {
			return err
		}
		for i, row := range rows {
			ingredients, err := rowsUnder(row, "ingredients")
			if err != nil {
				return fmt.Errorf("row %d of the result's %s: %w", i, recipeRows, err)
			}
			for _, in := range ingredients {
				if _, missing := in["missing"]; missing && !slices.Contains(names, fmt.Sprint(in["name"])) {
					return fmt.Errorf("row %d of the result's %s has missing for %v, want it only for %v", i, recipeRows, in["name"], names)
				}
			}
		}
		return nil
	}
}

// warningNames returns a Check that requires the result's warnings to be a
// list of texts of which at least one holds name: a warning on a row names
// what the row is of.
func warningNames(name string) func(map[string]any) error {
	return func(result map[string]any) error {
		warnings, ok := result["warnings"].([]any)
		if !ok {
			return fmt.Errorf("the result's warnings are %v, want a list of texts", result["warnings"])
		}
		for _, w := range warnings {
			if s, ok := w.(string); ok && strings.Contains(s, name) {
				return nil
			}
		}
		return fmt.Errorf("no warning of the result names %s: %v", name, warnings)
	}
}

// leastDemandWanted is the least demand at which a station wants a
// commodity: search.DefaultMinDemand, written out here, as the comment on
// Scenario.Check allows, because this package imports no project package.
// Spansh lists a commodity a station sells with a demand of 1, which is no
// demand.
const leastDemandWanted = 2

// marketOf returns a Check that requires an answer of station_market to be
// the market of the station named station in Sol, asked from Sol: the
// answer names Sol, and its station is station, in Sol, at 0 ly; its counts
// other_stations_named, total and not_traded are numbers of 0 or more, and
// total is at least the rows of the page; every row has a commodity with
// text, both marks, at least one of them true, each following its figure,
// for_sale exactly when supply is above 0 and wanted exactly when demand is
// leastDemandWanted or more, and no price below 0; the rows are in order of
// category and then commodity, ignoring case; with rows, market_updated_at
// has text; and a list of prohibited goods, when present, names each with
// text. It asserts no count, price or commodity's name, which change from
// day to day.
func marketOf(station string) func(map[string]any) error {
	return all(
		resultIs("reference_system", "Sol"),
		resultHas("station", fieldsAre(map[string]any{"name": station, "system": "Sol", "distance_ly": 0.0})),
		resultPasses(atLeast("other_stations_named", 0)),
		resultPasses(atLeast("total", 0)),
		resultPasses(atLeast("not_traded", 0)),
		totalCoversCommodities,
		eachRowOf(commodityRows, byCategoryThenCommodity,
			fieldHasText("commodity"),
			marksFollowFigures,
			atLeast("buy_price_cr", 0),
			atLeast("sell_price_cr", 0),
		),
		marketTimeWithRows,
		prohibitedNamesHaveText,
	)
}

// totalCoversCommodities requires an answer of station_market to give a
// total of at least the rows of its page.
func totalCoversCommodities(result map[string]any) error {
	rows, err := rowsUnder(result, commodityRows)
	if err != nil {
		return err
	}
	total, err := number(result, "total")
	if err != nil {
		return fmt.Errorf("the result %w", err)
	}
	if total < float64(len(rows)) {
		return fmt.Errorf("total is %v, below the %d rows of the page", total, len(rows))
	}
	return nil
}

// marksFollowFigures requires a row of station_market to have for_sale and
// wanted, each true or false, at least one of them true, for_sale true
// exactly when supply is above 0, and wanted true exactly when demand is
// leastDemandWanted or more.
func marksFollowFigures(row map[string]any) error {
	forSale, ok := row["for_sale"].(bool)
	if !ok {
		return fmt.Errorf("for_sale is %v, want true or false", row["for_sale"])
	}
	wanted, ok := row["wanted"].(bool)
	if !ok {
		return fmt.Errorf("wanted is %v, want true or false", row["wanted"])
	}
	if !forSale && !wanted {
		return errors.New("is neither for_sale nor wanted")
	}
	supply, err := number(row, "supply")
	if err != nil {
		return err
	}
	demand, err := number(row, "demand")
	if err != nil {
		return err
	}
	if forSale != (supply > 0) {
		return fmt.Errorf("for_sale is %v with a supply of %v", forSale, supply)
	}
	if wanted != (demand >= leastDemandWanted) {
		return fmt.Errorf("wanted is %v with a demand of %v", wanted, demand)
	}
	return nil
}

// byCategoryThenCommodity requires the rows of station_market in order of
// category and then commodity, each compared ignoring case; a row with no
// category sorts as an empty one.
func byCategoryThenCommodity(rows []map[string]any) error {
	key := func(row map[string]any) (string, string) {
		category, _ := row["category"].(string)
		commodity, _ := row["commodity"].(string)
		return strings.ToLower(category), strings.ToLower(commodity)
	}
	for i := 1; i < len(rows); i++ {
		ac, an := key(rows[i-1])
		bc, bn := key(rows[i])
		if ac > bc || (ac == bc && an > bn) {
			return fmt.Errorf("rows %d and %d are not in order of category and then commodity: %v, %v before %v, %v",
				i-1, i, rows[i-1]["category"], rows[i-1]["commodity"], rows[i]["category"], rows[i]["commodity"])
		}
	}
	return nil
}

// marketTimeWithRows requires an answer of station_market that has rows to
// say when the market was last reported, in market_updated_at.
func marketTimeWithRows(result map[string]any) error {
	rows, err := rowsUnder(result, commodityRows)
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return nil
	}
	return resultPasses(fieldHasText("market_updated_at"))(result)
}

// prohibitedNamesHaveText requires the prohibited_commodities of an answer
// of station_market, when present, to be a list of texts that are not
// empty.
func prohibitedNamesHaveText(result map[string]any) error {
	raw, ok := result["prohibited_commodities"]
	if !ok {
		return nil
	}
	list, ok := raw.([]any)
	if !ok {
		return fmt.Errorf("prohibited_commodities is %T, want a list", raw)
	}
	for i, v := range list {
		if s, ok := v.(string); !ok || s == "" {
			return fmt.Errorf("entry %d of prohibited_commodities is %v, want a text that is not empty", i, v)
		}
	}
	return nil
}

// prohibitedListOrNote requires an answer of station_market to give exactly
// one of these: a list of prohibited goods, each named with text, or a
// prohibited_note with text, which says that Spansh lists none.
func prohibitedListOrNote(result map[string]any) error {
	_, listed := result["prohibited_commodities"]
	note, _ := result["prohibited_note"].(string)
	_, noted := result["prohibited_note"]
	switch {
	case listed && noted:
		return errors.New("the result has both prohibited_commodities and prohibited_note")
	case listed:
		if err := listNotEmpty("prohibited_commodities")(result); err != nil {
			return fmt.Errorf("the result's %w", err)
		}
		return prohibitedNamesHaveText(result)
	case note != "":
		return nil
	}
	return fmt.Errorf("the result has no prohibited_commodities and a prohibited_note of %v, want a text", result["prohibited_note"])
}

// noRowOf returns a Check that requires no row of the result's list of rows
// under key to have field equal to any of unwanted: a commodity the station
// does not trade is left out of current_market's rows.
func noRowOf(key, field string, unwanted ...any) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		for i, row := range rows {
			if slices.Contains(unwanted, row[field]) {
				return fmt.Errorf("row %d of the result's %s has %s %v, which no row may have", i, key, field, row[field])
			}
		}
		return nil
	}
}

// notKnownHowHolds returns a Check that requires the entry of the result's
// not_known that names part to have a how_to_get_it that is a text holding
// each of words: the answer says how the game comes to write what it lacks.
func notKnownHowHolds(part string, words ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		list, _ := result["not_known"].([]any)
		for _, e := range list {
			entry, _ := e.(map[string]any)
			if entry["part"] != part {
				continue
			}
			how, ok := entry["how_to_get_it"].(string)
			if !ok {
				return fmt.Errorf("the not_known entry of %s has how_to_get_it %v, want a text", part, entry["how_to_get_it"])
			}
			for _, w := range words {
				if !strings.Contains(how, w) {
					return fmt.Errorf("the how_to_get_it of %s is %q, which lacks %q", part, how, w)
				}
			}
			return nil
		}
		return fmt.Errorf("the result's not_known has no entry of %s: %v", part, result["not_known"])
	}
}

// textsAre returns a Check that requires the result's field to be a list of
// exactly texts, in order, and an empty list when there are none: the names
// typed that an answer gives back.
func textsAre(field string, texts ...string) func(map[string]any) error {
	return func(result map[string]any) error {
		got, ok := result[field].([]any)
		if !ok {
			return fmt.Errorf("the result's %s is %v, want a list", field, result[field])
		}
		want := make([]any, len(texts))
		for i, s := range texts {
			want[i] = s
		}
		if !reflect.DeepEqual(got, want) {
			return fmt.Errorf("the result's %s is %v, want %v", field, got, want)
		}
		return nil
	}
}

// resultIsBeforeAsOf returns a Check that requires the result's field to be a
// time exactly d before its as_of. The distance of two times of a folder is
// the same when a test asks the folder moved in time; neither time is.
func resultIsBeforeAsOf(field string, d time.Duration) func(map[string]any) error {
	return func(result map[string]any) error {
		if err := isBeforeAsOf(result, result[field], d); err != nil {
			return fmt.Errorf("the result's %s %w", field, err)
		}
		return nil
	}
}

// rowsAreBeforeAsOf returns a Check that requires the result's list under key
// to have as many rows as ds, and field of each to be a time exactly its d
// before the result's as_of.
func rowsAreBeforeAsOf(key, field string, ds ...time.Duration) func(map[string]any) error {
	return func(result map[string]any) error {
		rows, err := rowsUnder(result, key)
		if err != nil {
			return err
		}
		if len(rows) != len(ds) {
			return fmt.Errorf("the result's %s has %d rows, want %d", key, len(rows), len(ds))
		}
		for i, row := range rows {
			if err := isBeforeAsOf(result, row[field], ds[i]); err != nil {
				return fmt.Errorf("the %s of row %d of the result's %s %w", field, i, key, err)
			}
		}
		return nil
	}
}

// isBeforeAsOf reports what keeps v from being a time exactly d before the
// result's as_of, or nil.
func isBeforeAsOf(result map[string]any, v any, d time.Duration) error {
	asOf, ok := utcTime(result["as_of"])
	if !ok {
		return fmt.Errorf("has no as_of to compare with: %v", result["as_of"])
	}
	at, ok := utcTime(v)
	if !ok {
		return fmt.Errorf("is %v, want a time in UTC", v)
	}
	if got := asOf.Sub(at); got != d {
		return fmt.Errorf("is %s before as_of, want %s", got, d)
	}
	return nil
}

// routeIsWhole is a Check that requires an answer of plan_route to show one
// whole route, whatever the way it takes: a row of stops for the start, from
// from_system, and one for each of jumps, numbered from 0 to the last, which is
// to_system with nothing left to go; stops_total and the counts of the stops to
// boost and to refuel at agreeing with the rows; and no further page.
func routeIsWhole(result map[string]any) error {
	stops, err := rowsUnder(result, stopRows)
	if err != nil {
		return err
	}
	jumps, err := number(result, "jumps")
	if err != nil {
		return fmt.Errorf("the result %w", err)
	}
	if jumps < 1 || float64(len(stops)) != jumps+1 {
		return fmt.Errorf("the result has %v jumps and %d stops, want one jump or more and one stop more than jumps", jumps, len(stops))
	}
	marked := map[string]float64{}
	for i, stop := range stops {
		if stop["jump"] != float64(i) {
			return fmt.Errorf("stop %d of the route is numbered %v", i, stop["jump"])
		}
		for _, mark := range []string{"supercharge_here", "refuel_here"} {
			if stop[mark] == true {
				marked[mark]++
			}
		}
	}
	first, last := stops[0], stops[len(stops)-1]
	if first["system"] != result["from_system"] || last["system"] != result["to_system"] {
		return fmt.Errorf("the route goes from %v to %v, want from %v to %v", first["system"], last["system"], result["from_system"], result["to_system"])
	}
	return all(
		resultIs("stops_total", jumps+1),
		resultIs("boosted_jumps", marked["supercharge_here"]),
		resultIs("refuel_stops", marked["refuel_here"]),
		resultIs("injected_jumps", 0.0),
		resultIs("page", 0.0),
		resultLacks("next_page"),
		rowOf(stopRows, len(stops)-1, near("to_destination_ly", 0, 0.01)),
	)(result)
}
