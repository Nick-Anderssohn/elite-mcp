package spansh

import (
	"context"
	"encoding/json"
	"fmt"
	"iter"
	"slices"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds how a search is sorted: Spansh's lists of the fields it can
// sort by, the sort keys of a request, and reading what each row was sorted by.
// Spansh skips a sort key it does not know, with status 200 and no error, and
// sorts by the next one, so no field is sent that its list does not hold.

// sortableList is Spansh's list of the fields one kind of search can be sorted
// by. path is where it is fetched from, below the base URL, and the key it is
// kept under.
type sortableList struct {
	kind string // the kind of search, as in the path
	path string
}

// sortableSystems is the list of the systems search.
var sortableSystems = sortableList{kind: "systems", path: "/api/systems/sortable_fields"} // GET

// String names the list in an error.
func (l sortableList) String() string { return l.kind + " sortable_fields" }

// distanceField is the field every kind of search sorts by without asking its
// list, as every search did before there were other orders.
const distanceField = "distance"

// sortField is what one order of a search is at Spansh: the field, which is
// also the key of a row that holds what the row was sorted by, and how that key
// is read. read is nil for distance alone, which no row's value is read for.
type sortField struct {
	name string
	read func(raw json.RawMessage, d search.SortDirection) (search.SortValue, error)
}

// spanshOrder is the order of one search at Spansh, for a kind of search with
// orders by an entry of a list.
type spanshOrder struct {
	field string // Spansh's field
	entry string // the entry of a list it is sorted by; "" for a field of its own
	// value is the key of a row that holds what it was sorted by, and how it is
	// read. Its read is nil for distance and price: the domain checks those from
	// the row's own distance and offer, so no value is read for them.
	value sortField
}

// systemSortFields maps each order of a system search to Spansh's field.
var systemSortFields = map[search.SystemOrder]sortField{
	search.SystemOrderDistance:                 {name: distanceField},
	search.SystemOrderAllegiance:               {"allegiance", readWord},
	search.SystemOrderBodyCount:                {"body_count", readNumber},
	search.SystemOrderControllingFaction:       {"controlling_minor_faction", readWord},
	search.SystemOrderControllingFactionState:  {"controlling_minor_faction_state", readWord},
	search.SystemOrderControllingPower:         {"controlling_power", readWord},
	search.SystemOrderEstimatedMappingValue:    {"estimated_mapping_value", readNumber},
	search.SystemOrderEstimatedScanValue:       {"estimated_scan_value", readNumber},
	search.SystemOrderGovernment:               {"government", readWord},
	search.SystemOrderLandmarkValue:            {"landmark_value", readNumber},
	search.SystemOrderName:                     {"name", readWord},
	search.SystemOrderNearestPopulatedDistance: {"nearest_populated_distance", readNumber},
	search.SystemOrderPopulation:               {"population", readNumber},
	search.SystemOrderPowerControlPercent:      {"power_state_control_progress", readPercent},
	search.SystemOrderPowerReinforcement:       {"power_state_reinforcement", readNumber},
	search.SystemOrderPowerState:               {"power_state", readWord},
	search.SystemOrderPowerUndermining:         {"power_state_undermining", readNumber},
	search.SystemOrderPowers:                   {"power", readListEnd},
	search.SystemOrderPrimaryEconomy:           {"primary_economy", readWord},
	search.SystemOrderRegion:                   {"region", readWord},
	search.SystemOrderSecondaryEconomy:         {"secondary_economy", readWord},
	search.SystemOrderSecurity:                 {"security", readWord},
	search.SystemOrderUpdatedAt:                {"updated_at", readTime},
	search.SystemOrderX:                        {"x", readNumber},
	search.SystemOrderY:                        {"y", readNumber},
	search.SystemOrderZ:                        {"z", readNumber},
}

// sortDirections maps each direction to Spansh's word for it.
var sortDirections = map[search.SortDirection]string{
	search.SortAscending:  "asc",
	search.SortDescending: "desc",
}

// systemSort returns Spansh's field for the order of q. An order the mapping
// lacks is the caller's bug, not a contract error: Normalize lets none through.
func systemSort(q search.SystemQuery) (sortField, error) {
	field, ok := systemSortFields[q.Sort.By]
	if !ok {
		return sortField{}, fmt.Errorf("spansh: no field for the system order %q; was the query normalised?", q.Sort.By)
	}
	return field, nil
}

// sortKeys returns the sort keys of a search by field in the direction d: for
// distance that key alone, and for any other field the field, then distance,
// nearest first, so that rows of one value come nearest first. entry is the
// entry of a list the field is sorted by, in Spansh's own spelling, or "" for a
// field of its own. order is the order as a caller writes it, for the error.
//
// It is the one place such keys are written, and it asks list for the field
// first, so no order can go around the list: a field the list lacks is a
// *search.SourceOrderMissingError, a contract error, and distance needs no list
// and fetches none.
func (c *Client) sortKeys(ctx context.Context, list sortableList, order, field, entry string, d search.SortDirection) ([]sortKey, error) {
	direction, ok := sortDirections[d]
	if !ok {
		return nil, noDirection(d)
	}
	if field == distanceField {
		return []sortKey{byField(distanceField, direction)}, nil
	}
	fields, err := c.sortable(ctx, list)
	if err != nil {
		return nil, err
	}
	if !slices.Contains(fields, field) {
		return nil, &search.SourceOrderMissingError{
			SourceContractError: *contractError(fmt.Sprintf("%q is not in Spansh's %s list", field, list), nil),
			List:                list.String(),
			Order:               order,
			Field:               field,
		}
	}
	first := byField(field, direction)
	if entry != "" {
		first = byEntry(field, direction, entry)
	}
	return []sortKey{first, nearestFirst}, nil
}

// sortNameListed checks that name, the name of an order that takes one of v, is
// a name of v's list, and nothing for an order that takes none, whose v is "".
// One that is not did not come through Names: the caller's bug, so not a
// contract error. It is checked before a sort key is written, so a name Spansh
// does not list is never sent.
func (c *Client) sortNameListed(ctx context.Context, v search.OpenVocabulary, name string) error {
	if v == "" {
		return nil
	}
	names, err := c.Names(ctx, v)
	if err != nil {
		return err
	}
	if !slices.Contains(names, name) {
		return fmt.Errorf("spansh: %q is no %s Spansh lists; was it resolved through Names?", name, v)
	}
	return nil
}

// noDirection is the error for a direction Spansh has no word for, the caller's
// bug: Normalize lets none through.
func noDirection(d search.SortDirection) error {
	return fmt.Errorf("spansh: no mapping for the sort direction %q; was the query normalised?", d)
}

// sortable returns the fields of list, fetching it on first use and keeping it
// for the life of the process, as the value lists are kept.
func (c *Client) sortable(ctx context.Context, list sortableList) ([]string, error) {
	fields, err := c.sortables.get(ctx, list.path, func(ctx context.Context) ([]string, error) {
		var raw json.RawMessage
		if err := c.http.GetJSON(ctx, c.base+list.path, &raw); err != nil {
			return nil, err
		}
		return decodeSortableFields(raw)
	})
	if err != nil {
		return nil, failure("the "+list.String()+" list", err)
	}
	return fields, nil
}

// sortableAnswer is the answer to a request for a list of sortable fields:
// {"fields": [{"field": "allegiance", "type": "string"}, ...]}. It is no value
// list, whose values stand under values.
type sortableAnswer struct {
	Fields []struct {
		Field string `json:"field"`
	} `json:"fields"`
}

// decodeSortableFields decodes a list of sortable fields into the fields'
// names, in Spansh's order. An answer that does not decode, that lists nothing
// or that holds an entry with no name is a *search.SourceContractError.
func decodeSortableFields(data []byte) ([]string, error) {
	var answer sortableAnswer
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, contractError("a list of sortable fields does not decode", err)
	}
	if len(answer.Fields) == 0 {
		return nil, contractError("a list of sortable fields has no fields", nil)
	}
	fields := make([]string, len(answer.Fields))
	for i, f := range answer.Fields {
		if f.Field == "" {
			return nil, contractError(fmt.Sprintf("entry %d of a list of sortable fields has no name", i), nil)
		}
		fields[i] = f.Field
	}
	return fields, nil
}

// decodeSortValues reads what each row of data, the answer of a search sorted
// by field in the direction d, was sorted by, in the answer's order: from the
// field's own key and from nothing else of the row, so that a figure Spansh
// does not give is no value, whatever the row's decoded field holds. A missing
// key and null are no value, as is what field.read finds empty. A value of
// another type is a *search.SourceContractError that names the row and the key.
// field is any but distance. field.name is the key that is read: for a search by
// one entry of a list that is the list's key, which can differ from the field it
// was asked for by (see entryField).
func decodeSortValues(data []byte, field sortField, d search.SortDirection) ([]search.SortValue, error) {
	rows, err := rawRows(data)
	if err != nil {
		return nil, err
	}
	values := make([]search.SortValue, len(rows))
	for i, row := range rows {
		raw := row[field.name]
		if isNull(raw) {
			continue
		}
		var err error
		if values[i], err = field.read(raw, d); err != nil {
			return nil, contractError(fmt.Sprintf("the %s of row %d does not decode, and the rows were sorted by it", field.name, i), err)
		}
	}
	return values, nil
}

// rawRows returns the rows of data, a search's answer, each with its keys still
// raw, for reading a key that is named by a variable.
func rawRows(data []byte) ([]map[string]json.RawMessage, error) {
	var answer struct {
		Results []map[string]json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, contractError("the rows of a search do not decode", err)
	}
	return answer.Results, nil
}

// The ways a key is read. Each is given a key that is there and not null.

// readNumber reads a number in the server's own unit.
func readNumber(raw json.RawMessage, _ search.SortDirection) (search.SortValue, error) {
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return search.SortValue{}, err
	}
	return search.SortNumber(v), nil
}

// readPercent reads a fraction of 1 as a percentage.
func readPercent(raw json.RawMessage, _ search.SortDirection) (search.SortValue, error) {
	var v float64
	if err := json.Unmarshal(raw, &v); err != nil {
		return search.SortValue{}, err
	}
	return search.SortNumber(v * 100), nil
}

// readTime reads a time.
func readTime(raw json.RawMessage, _ search.SortDirection) (search.SortValue, error) {
	var v time.Time
	if err := json.Unmarshal(raw, &v); err != nil {
		return search.SortValue{}, err
	}
	return search.SortTime(v), nil
}

// readWord reads one of Spansh's words as it writes it, never as the domain's
// value for it, by which the rows are not sorted. An empty one is no value.
func readWord(raw json.RawMessage, _ search.SortDirection) (search.SortValue, error) {
	var v string
	if err := json.Unmarshal(raw, &v); err != nil {
		return search.SortValue{}, err
	}
	return search.SortWord(v), nil
}

// readListEnd reads the entry of a list of words that Spansh sorts by: the
// first of them in the order of their bytes when ascending, and the last when
// descending. An empty list is no value, and an empty entry none of it.
func readListEnd(raw json.RawMessage, d search.SortDirection) (search.SortValue, error) {
	var list []string
	if err := json.Unmarshal(raw, &list); err != nil {
		return search.SortValue{}, err
	}
	list = slices.DeleteFunc(list, func(w string) bool { return w == "" })
	if len(list) == 0 {
		return search.SortValue{}, nil
	}
	if d == search.SortDescending {
		return search.SortWord(slices.Max(list)), nil
	}
	return search.SortWord(slices.Min(list)), nil
}

// readEntry returns the way to read, from a list that holds an entry for each of
// several names, such as {"name": "Refinery", "share": 80}, the number under the
// key value of the entry whose key entryName holds entry, the first when there
// are two. A list without that entry, and an entry without that number, are no
// value.
func readEntry(entryName, value, entry string) func(json.RawMessage, search.SortDirection) (search.SortValue, error) {
	return func(raw json.RawMessage, d search.SortDirection) (search.SortValue, error) {
		for e, err := range entriesNamed(raw, entryName, entry) {
			if err != nil {
				return search.SortValue{}, err
			}
			if isNull(e[value]) {
				return search.SortValue{}, nil
			}
			return readNumber(e[value], d)
		}
		return search.SortValue{}, nil
	}
}

// entriesNamed yields, from raw, a list of entries, each whose key entryName
// holds entry, in the list's order. An entry without that key is skipped. What
// does not decode is yielded as an error, and ends it. Entries are read only as
// far as the caller goes, so one of another shape after the last it takes is no
// error.
func entriesNamed(raw json.RawMessage, entryName, entry string) iter.Seq2[map[string]json.RawMessage, error] {
	return func(yield func(map[string]json.RawMessage, error) bool) {
		var list []map[string]json.RawMessage
		if err := json.Unmarshal(raw, &list); err != nil {
			yield(nil, err)
			return
		}
		for _, e := range list {
			if isNull(e[entryName]) {
				continue
			}
			var name string
			if err := json.Unmarshal(e[entryName], &name); err != nil {
				yield(nil, err)
				return
			}
			if name == entry && !yield(e, nil) {
				return
			}
		}
	}
}
