package scenarios

import (
	"errors"
	"fmt"
	"slices"
)

// rowRule reports what is wrong with one row, or nil.
type rowRule func(row map[string]any) error

// order says whether a check also requires the rows in order of distance.
type order bool

const (
	byDistance order = true
	anyOrder   order = false
)

// eachRow returns a Check that requires every row of the result's stations
// list to pass every rule, and, with byDistance, the rows to be in order of
// distance_ly.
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
		if o == byDistance {
			return inDistanceOrder(rows)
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

func inDistanceOrder(rows []map[string]any) error {
	for i := 1; i < len(rows); i++ {
		a, err := number(rows[i-1], "distance_ly")
		if err != nil {
			return fmt.Errorf("row %d: %w", i-1, err)
		}
		b, err := number(rows[i], "distance_ly")
		if err != nil {
			return fmt.Errorf("row %d: %w", i, err)
		}
		if a > b {
			return fmt.Errorf("rows %d and %d are not in order of distance_ly: %v before %v", i-1, i, a, b)
		}
	}
	return nil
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
