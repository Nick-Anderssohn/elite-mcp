package scenarios

import (
	"errors"
	"fmt"
	"slices"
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
	return func(result map[string]any) error {
		rows, err := stationRows(result)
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
	return func(result map[string]any) error {
		if err := fieldIs(field, want)(result); err != nil {
			return fmt.Errorf("the result %w", err)
		}
		return nil
	}
}

// stationRows returns the result's stations list. A correct answer always
// has one, empty when nothing matched.
func stationRows(result map[string]any) ([]map[string]any, error) {
	raw, ok := result["stations"]
	if !ok {
		return nil, errors.New("the result has no stations list")
	}
	list, ok := raw.([]any)
	if !ok {
		return nil, fmt.Errorf("stations is %T, want a list", raw)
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

// listHasEntry requires the row's list field to hold one object whose fields
// include every field of want, with the same values: a module's name, class
// and rating must all be on the one entry. Numbers in want are float64, as
// JSON decodes them.
func listHasEntry(field string, want map[string]any) rowRule {
	return func(row map[string]any) error {
		raw, ok := row[field]
		if !ok {
			return fmt.Errorf("has no %s list", field)
		}
		list, ok := raw.([]any)
		if !ok {
			return fmt.Errorf("%s is %T, want a list", field, raw)
		}
		for _, v := range list {
			entry, ok := v.(map[string]any)
			if !ok {
				return fmt.Errorf("an entry of %s is %T, want an object", field, v)
			}
			if hasFields(entry, want) {
				return nil
			}
		}
		return fmt.Errorf("%s %v has no entry with %v", field, list, want)
	}
}

// hasFields reports whether entry has every field of want, each with the
// same value.
func hasFields(entry, want map[string]any) bool {
	for k, w := range want {
		if got, ok := entry[k]; !ok || got != w {
			return false
		}
	}
	return true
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
