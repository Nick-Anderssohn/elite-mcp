package spansh

import (
	"fmt"
	"maps"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the owner's rule that a search sorts by every field Spansh
// can sort it by: each field of a recorded list of Spansh's sortable fields is
// an order of each tool of its kind, or stands with a reason in
// docs/features.md, never both and never neither.

// The document that holds the reasons, and the heading they stand under.
const (
	sortFeaturesDocument = "../../docs/features.md"
	sortReasonsHeading   = "Sort orders of Spansh no search offers"
)

// sortedKind is one kind of search the rule covers: Spansh's list for it, whose
// recorded answer is responses/sortable_fields/<kind>.json, and the orders of
// each of its tools. A kind joins with its list and its tools.
type sortedKind struct {
	list  sortableList
	tools []sortedTool
}

// sortedTool is a tool and, for each of its orders, the fields the adapter
// sends for it. An order may stand for more than one.
type sortedTool struct {
	name   string
	orders map[string][]string
}

// sortedKinds returns every kind the rule covers. The fields are the adapter's
// own mapping, and the orders the domain's list, to which searchtools holds the
// tool's schema.
func sortedKinds() []sortedKind {
	systems := map[string][]string{}
	for _, by := range search.AllSystemOrders() {
		systems[string(by)] = []string{systemSortFields[by].name}
	}
	return []sortedKind{
		{sortableSystems, []sortedTool{{"find_systems", systems}}},
		{sortableStations, []sortedTool{
			{"find_stations", stationToolOrders(false)},
			{"find_commodity_markets", stationToolOrders(true)},
			{"find_ships_and_modules", stationToolOrders(false)},
		}},
		{sortableBodies, []sortedTool{
			{"find_bodies", bodyToolOrders(search.AllBodyOrders())},
			{"find_stars", bodyToolOrders(search.AllStarOrders())},
		}},
	}
}

// bodyToolOrders returns the orders of a tool over body records, by its own
// list, with the field of each. One with no field has the empty name, which no
// list holds.
func bodyToolOrders[O ~string](all []O) map[string][]string {
	orders := map[string][]string{}
	for _, by := range all {
		orders[string(by)] = []string{bodySortFields[search.BodyOrder(by)].name}
	}
	return orders
}

// stationToolOrders returns the orders of a station tool with their fields: of
// one whose searches can have a market part, or of one whose never do. An order
// by a figure of the commodity stands for two fields, one of each trade side.
func stationToolOrders(market bool) map[string][]string {
	orders := map[string][]string{}
	for _, by := range search.StationSortsFor(market) {
		if by.NeedsMarket() {
			for _, side := range search.AllTradeSides() {
				field, _ := marketSortField(by, side)
				orders[string(by)] = append(orders[string(by)], field.name)
			}
			continue
		}
		// An order with no field is one with an empty name, which no list holds.
		field := stationSortFields[by].name
		if entry, ok := stationEntryFields[by]; ok {
			field = entry.name
		}
		orders[string(by)] = []string{field}
	}
	return orders
}

// used returns the fields the orders of k's tools stand for, each once, sorted.
func (k sortedKind) used() []string {
	var out []string
	for _, tool := range k.tools {
		for _, fields := range tool.orders {
			out = append(out, fields...)
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// recordedSortableFields returns the recorded list of sortable fields.
func recordedSortableFields(t testing.TB, list sortableList) []string {
	t.Helper()
	fields, err := decodeSortableFields(readFile(t, path.Join("responses", kindSortableFields, list.kind+".json")))
	if err != nil {
		t.Fatal(err)
	}
	return fields
}

// sortReason is a field of Spansh's a tool does not sort by, with why.
type sortReason struct{ tool, field, why string }

// sortNames is a cell of the table that holds nothing but names in backquotes,
// parted by commas; sortName is one of them.
var (
	sortNames = regexp.MustCompile("^`[a-z0-9_]+`(, `[a-z0-9_]+`)*$")
	sortName  = regexp.MustCompile("`([a-z0-9_]+)`")
)

// readSortReasons reads the table of docs/features.md. A row of it stands for
// each of its tools with each of its fields.
func readSortReasons(t *testing.T) []sortReason {
	t.Helper()
	data, err := os.ReadFile(sortFeaturesDocument)
	if err != nil {
		t.Fatal(err)
	}
	sections := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n## "+sortReasonsHeading+"\n")
	if len(sections) != 2 {
		t.Fatalf("%s has the heading %q %d times, want once", sortFeaturesDocument, sortReasonsHeading, len(sections)-1)
	}
	section, _, _ := strings.Cut(sections[1], "\n## ")
	var rows []string
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "|") {
			rows = append(rows, line)
		}
	}
	if len(rows) < 3 || rows[0] != "| Tools | Spansh's field | Why |" || rows[1] != "|---|---|---|" {
		t.Fatalf("the section %q of %s does not hold the table of tools, Spansh's field and why", sortReasonsHeading, sortFeaturesDocument)
	}
	var out []sortReason
	for _, row := range rows[2:] {
		cells := strings.Split(strings.Trim(row, "|"), "|")
		if len(cells) != 3 {
			t.Fatalf("a row of the section %q has %d cells, want 3: %s", sortReasonsHeading, len(cells), row)
		}
		tools, fields := strings.TrimSpace(cells[0]), strings.TrimSpace(cells[1])
		if !sortNames.MatchString(tools) || !sortNames.MatchString(fields) {
			t.Fatalf("a row of the section %q names its tools or fields otherwise than in backquotes, parted by commas: %s", sortReasonsHeading, row)
		}
		for _, tool := range sortName.FindAllStringSubmatch(tools, -1) {
			for _, field := range sortName.FindAllStringSubmatch(fields, -1) {
				out = append(out, sortReason{tool: tool[1], field: field[1], why: strings.TrimSpace(cells[2])})
			}
		}
	}
	return out
}

// sortCoverageProblems returns what is wrong with the orders and the reasons,
// or nothing. listed gives Spansh's list of a kind. It finds a field of a list
// that a tool of its kind neither offers nor has a reason for, one with both or
// with two reasons, an order whose field the list lacks, a reason for a field
// the list lacks, for a tool of no kind, and an empty reason.
func sortCoverageProblems(kinds []sortedKind, listed func(sortableList) []string, reasons []sortReason) []string {
	var problems []string
	covered := map[string]bool{}
	for _, kind := range kinds {
		list := listed(kind.list)
		for _, tool := range kind.tools {
			covered[tool.name] = true
			offered := map[string]bool{}
			for _, order := range slices.Sorted(maps.Keys(tool.orders)) {
				for _, field := range tool.orders[order] {
					offered[field] = true
					if !slices.Contains(list, field) {
						problems = append(problems, fmt.Sprintf("%s sorts by %s through %q, which Spansh's list lacks", tool.name, order, field))
					}
				}
			}
			explained := map[string]int{}
			for _, r := range reasons {
				if r.tool != tool.name {
					continue
				}
				explained[r.field]++
				if !slices.Contains(list, r.field) {
					problems = append(problems, fmt.Sprintf("%s has a reason for %q, which Spansh's list lacks", tool.name, r.field))
				}
				if r.why == "" {
					problems = append(problems, fmt.Sprintf("%s has an empty reason for %q", tool.name, r.field))
				}
			}
			for _, field := range list {
				switch n := explained[field]; {
				case !offered[field] && n == 0:
					problems = append(problems, fmt.Sprintf("%s neither sorts by %q nor has a reason: give it an order, or a reason under %q in %s", tool.name, field, sortReasonsHeading, sortFeaturesDocument))
				case offered[field] && n > 0:
					problems = append(problems, fmt.Sprintf("%s sorts by %q and has a reason why it does not", tool.name, field))
				case n > 1:
					problems = append(problems, fmt.Sprintf("%s has %d reasons for %q, want one", tool.name, n, field))
				}
			}
		}
	}
	for _, r := range reasons {
		if !covered[r.tool] {
			problems = append(problems, fmt.Sprintf("a reason for %q names %s, which is none of the searches covered", r.field, r.tool))
		}
	}
	return problems
}

// TestEverySortableFieldIsCovered holds the rule on the recorded lists, the
// adapter's orders and docs/features.md, of all tools together and of each
// alone; and, on a station tool's entries with one left out and on made-up ones,
// that the check finds each thing that can be wrong.
func TestEverySortableFieldIsCovered(t *testing.T) {
	t.Run("recorded", func(t *testing.T) {
		for _, problem := range sortCoverageProblems(sortedKinds(), func(l sortableList) []string { return recordedSortableFields(t, l) }, readSortReasons(t)) {
			t.Error(problem)
		}
	})

	// Each tool alone, against the whole recorded list and its own reasons.
	listed := func(l sortableList) []string { return recordedSortableFields(t, l) }
	toolReasons := func(tool string) []sortReason {
		return slices.DeleteFunc(readSortReasons(t), func(r sortReason) bool { return r.tool != tool })
	}
	for _, kind := range sortedKinds() {
		for _, tool := range kind.tools {
			t.Run(tool.name, func(t *testing.T) {
				if tool.name != "find_systems" && len(listed(kind.list)) != 55 {
					t.Errorf("the recorded list holds %d fields, want 55", len(listed(kind.list)))
				}
				for _, problem := range sortCoverageProblems([]sortedKind{{kind.list, []sortedTool{tool}}}, listed, toolReasons(tool.name)) {
					t.Error(problem)
				}
			})
		}
	}
	// The same entries of a station tool with an order or a reason left out:
	// the check finds the fields that are then uncovered, and nothing else.
	for _, c := range []struct {
		name, tool, order, reason string
		uncovered                 []string // in the order of Spansh's list
	}{
		{"an_order_left_out", "find_stations", "station_state", "", []string{"state"}},
		{"an_order_of_two_fields_left_out", "find_commodity_markets", "quantity", "", []string{"market_demand", "market_supply"}},
		{"a_reason_left_out", "find_ships_and_modules", "", "body_name", []string{"body_name"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			tool := sortedTool{c.tool, stationToolOrders(c.tool == "find_commodity_markets")}
			reasons := toolReasons(c.tool)
			before := len(tool.orders) + len(reasons)
			delete(tool.orders, c.order)
			reasons = slices.DeleteFunc(reasons, func(r sortReason) bool { return r.field == c.reason })
			if after := len(tool.orders) + len(reasons); after != before-1 {
				t.Fatalf("%d entries left of %d, want one gone", after, before)
			}
			got := sortCoverageProblems([]sortedKind{{sortableStations, []sortedTool{tool}}}, listed, reasons)
			var want []string
			for _, field := range c.uncovered {
				want = append(want, fmt.Sprintf("%s neither sorts by %q nor has a reason", c.tool, field))
			}
			if !slices.EqualFunc(got, want, strings.HasPrefix) {
				t.Errorf("the check finds %q, want problems that start %q", got, want)
			}
		})
	}

	// The two tools over body records share one list: what neither covers is
	// found for both, and what only a star search lacks for that one alone.
	bodyKind := sortedKinds()[2]
	if bodyKind.list != sortableBodies || len(bodyKind.tools) != 2 {
		t.Fatalf("the third kind is %s with %d tools, want the bodies' with 2", bodyKind.list, len(bodyKind.tools))
	}
	bodyReasons := slices.DeleteFunc(readSortReasons(t), func(r sortReason) bool { return r.tool != "find_bodies" && r.tool != "find_stars" })
	for _, c := range []struct {
		name, added, reason string // a field added to the list, and one whose reasons are left out
		tools               []string
	}{
		{"a_new_field_of_the_bodies", "example_field", "", []string{"find_bodies", "find_stars"}},
		{"a_reason_of_both_body_tools_left_out", "", "landmarks", []string{"find_bodies", "find_stars"}},
		{"a_reason_of_the_star_search_left_out", "", "gravity", []string{"find_stars"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			list, field := recordedSortableFields(t, sortableBodies), c.reason
			if c.added != "" {
				list, field = append(list, c.added), c.added
			}
			reasons := slices.DeleteFunc(slices.Clone(bodyReasons), func(r sortReason) bool { return r.field == c.reason })
			got := sortCoverageProblems([]sortedKind{bodyKind}, func(sortableList) []string { return list }, reasons)
			var want []string
			for _, tool := range c.tools {
				want = append(want, fmt.Sprintf("%s neither sorts by %q nor has a reason", tool, field))
			}
			if !slices.EqualFunc(got, want, strings.HasPrefix) {
				t.Errorf("the check finds %q, want problems that start %q", got, want)
			}
		})
	}

	made := sortableList{kind: "examples"}
	list := []string{"distance", "size", "weight", "parts"}
	listed = func(sortableList) []string { return list }
	kinds := func(orders map[string][]string) []sortedKind {
		return []sortedKind{{made, []sortedTool{{"find_examples", orders}}}}
	}
	right := func() map[string][]string {
		return map[string][]string{"distance": {"distance"}, "mass": {"size", "weight"}}
	}
	with := func(order, field string) map[string][]string {
		orders := right()
		orders[order] = []string{field}
		return orders
	}
	reason := sortReason{"find_examples", "parts", "A list, which Spansh ignores."}
	if got := sortCoverageProblems(kinds(right()), listed, []sortReason{reason}); len(got) != 0 {
		t.Fatalf("the check finds fault with right entries, so what follows shows nothing: %q", got)
	}
	for _, c := range []struct {
		name    string
		orders  map[string][]string
		reasons []sortReason
		want    string
	}{
		{"neither_an_order_nor_a_reason", right(), nil, `find_examples neither sorts by "parts"`},
		{"an_order_and_a_reason", with("parts", "parts"), []sortReason{reason}, `find_examples sorts by "parts" and has a reason`},
		{"two_reasons", right(), []sortReason{reason, reason}, `find_examples has 2 reasons for "parts"`},
		{"a_reason_for_a_field_the_list_lacks", right(), []sortReason{reason, {"find_examples", "colour", "None has one."}}, `find_examples has a reason for "colour"`},
		{"a_reason_for_no_search_covered", right(), []sortReason{reason, {"find_others", "parts", "A list."}}, `a reason for "parts" names find_others`},
		{"an_empty_reason", right(), []sortReason{{"find_examples", "parts", ""}}, `find_examples has an empty reason for "parts"`},
		{"an_order_whose_field_the_list_lacks", with("colour", "colour"), []sortReason{reason}, `find_examples sorts by colour through "colour"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := sortCoverageProblems(kinds(c.orders), listed, c.reasons)
			if len(got) != 1 || !strings.HasPrefix(got[0], c.want) {
				t.Errorf("the check finds %q, want one problem that starts %q", got, c.want)
			}
		})
	}
}

// compareSortable compares a recorded list of sortable fields with Spansh's of
// today. A field that an order uses, one of used, and that is gone is a
// failure, since every search by it is refused. A field that is new, which
// needs an order or a reason, and one with a reason that is gone are notes. A
// live test fails on the first and logs the second.
func compareSortable(recorded, today, used []string) (failures, notes []string) {
	for _, field := range used {
		if !slices.Contains(today, field) {
			failures = append(failures, fmt.Sprintf("%q is gone, and an order uses it", field))
		}
	}
	for _, field := range recorded {
		if !slices.Contains(today, field) && !slices.Contains(used, field) {
			notes = append(notes, fmt.Sprintf("%q is gone; its reason in %s can go", field, sortFeaturesDocument))
		}
	}
	for _, field := range today {
		if !slices.Contains(recorded, field) {
			notes = append(notes, fmt.Sprintf("%q is new; it needs an order or a reason in %s", field, sortFeaturesDocument))
		}
	}
	return failures, notes
}

func TestCompareSortable(t *testing.T) {
	recorded, used := []string{"distance", "size", "parts"}, []string{"distance", "size"}
	for _, c := range []struct {
		name            string
		today           []string
		failures, notes []string // how each one starts
	}{
		{"the_same_in_another_order", []string{"parts", "size", "distance"}, nil, nil},
		{"a_field_an_order_uses_is_gone", []string{"distance", "parts"}, []string{`"size" is gone`}, nil},
		{"a_new_field", []string{"distance", "size", "parts", "colour"}, nil, []string{`"colour" is new`}},
		{"a_field_with_a_reason_is_gone", []string{"distance", "size"}, nil, []string{`"parts" is gone`}},
		{"a_field_renamed", []string{"distance", "bulk", "parts"}, []string{`"size" is gone`}, []string{`"bulk" is new`}},
	} {
		t.Run(c.name, func(t *testing.T) {
			failures, notes := compareSortable(recorded, c.today, used)
			if !slices.EqualFunc(failures, c.failures, strings.HasPrefix) || !slices.EqualFunc(notes, c.notes, strings.HasPrefix) {
				t.Errorf("failures %q and notes %q, want %q and %q", failures, notes, c.failures, c.notes)
			}
		})
	}
	t.Run("the_used_fields_of_a_kind", func(t *testing.T) {
		for _, kind := range sortedKinds() {
			if failures, notes := compareSortable(recordedSortableFields(t, kind.list), recordedSortableFields(t, kind.list), kind.used()); len(failures)+len(notes) != 0 {
				t.Errorf("%s: the recorded list differs from itself: %q, %q", kind.list, failures, notes)
			}
		}
	})
}
