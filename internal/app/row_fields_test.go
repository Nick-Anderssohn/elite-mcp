package app

import (
	"encoding/json"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
)

// The document that holds the reasons for the row fields no argument filters
// on, and the heading they stand under. A reason stands there and nowhere
// else.
const (
	featuresDocument = "../../docs/features.md"
	reasonsHeading   = "Row fields no argument filters on"
)

// filteredTools names the searches the rule holds for, each with the
// property of its answer that holds the rows.
var filteredTools = map[string]string{
	"find_stations":          "stations",
	"find_commodity_markets": "stations",
	"find_ships_and_modules": "stations",
	"find_bodies":            "bodies",
	"find_stars":             "stars",
	"find_systems":           "systems",
}

// The two openings a reason for any field can have: Spansh ignores the filter,
// or the field is the server's own and Spansh has nothing to filter on. That a
// filter could be built and is not is no reason: the owner ended that one on
// 2026-12-25.
var reasonOpenings = []string{"Spansh cannot: ", "The server's own: "}

// The third opening, and the one field it is a reason for: what a row was
// sorted by is shown only because the search sorted by it, and needs no filter.
const (
	sortsOwnOpening = "The sort's own: "
	sortValueField  = "sort_value"
)

// openingsFor returns the openings a reason for field can have.
func openingsFor(field string) []string {
	if field == sortValueField {
		return append(slices.Clone(reasonOpenings), sortsOwnOpening)
	}
	return reasonOpenings
}

// fieldArgument is a row field that an argument of its tool filters on. A
// field below another is named by its path below the row, with dots, as
// modules.price_cr.
type fieldArgument struct {
	tool, field, argument string
}

// fieldReason is a row field no argument filters on, with why.
type fieldReason struct {
	tool, field, why string
}

// rowFieldArguments returns the row fields of the six searches that an
// argument filters on, one entry for each. A field a tool gains needs an
// entry here, or a reason in docs/features.md.
func rowFieldArguments() []fieldArgument {
	var out []fieldArgument
	add := func(tool string, pairs ...[2]string) {
		for _, p := range pairs {
			out = append(out, fieldArgument{tool: tool, field: p[0], argument: p[1]})
		}
	}
	for _, tool := range []string{"find_stations", "find_commodity_markets", "find_ships_and_modules"} {
		add(tool, [][2]string{
			{"name", "station_name"},
			{"system", "reference_system_only"},
			{"type", "station_types"},
			{"kind", "include_fleet_carriers"},
			{"distance_ly", "max_distance_ly"},
			{"arrival_ls", "max_arrival_ls"},
			{"largest_pad", "large_pad_only"},
			{"planetary", "location"},
			{"carrier_docking_access", "carrier_docking_access"},
			{"carrier_record_updated_at", "updated_after"},
			{"visits.figure", "visits"},
			{"visits.value", "visits"},
		}...)
	}
	add("find_stations", [][2]string{
		{"updated_at", "updated_after"},
		{"age_hours", "updated_after"},
		{"services", "services"},
		{"material_trader", "material_trader"},
		{"technology_broker", "technology_broker"},
		{"government", "government"},
		{"allegiance", "allegiance"},
		{"body", "body_name"},
		{"controlling_faction", "controlling_faction"},
	}...)
	// The two others show these only to a call that gives the argument.
	for _, tool := range []string{"find_commodity_markets", "find_ships_and_modules"} {
		add(tool, [][2]string{
			{"updated_at", "updated_after"},
			{"material_trader", "material_trader"},
			{"technology_broker", "technology_broker"},
			{"government", "government"},
			{"allegiance", "allegiance"},
		}...)
	}
	add("find_commodity_markets", [][2]string{
		{"price_cr", "max_price_cr"},
		{"quantity", "min_quantity"},
		{"rare_good", "rare_goods"},
		{"home_station", "rare_goods"},
		{"home_rare_goods.commodity", "commodity"},
		{"home_rare_goods.price_cr", "max_price_cr"},
		{"home_rare_goods.supply", "min_quantity"},
		{"market_updated_at", "max_age_days"},
		{"market_age_hours", "max_age_days"},
	}...)
	add("find_ships_and_modules", [][2]string{
		{"ships.name", "ships"},
		{"ships.price_cr", "max_ship_price_cr"},
		{"modules.name", "modules"},
		{"modules.class", "modules"},
		{"modules.rating", "modules"},
		{"modules.price_cr", "modules"},
		{"shipyard_updated_at", "max_age_days"},
		{"shipyard_age_days", "max_age_days"},
		{"outfitting_updated_at", "max_age_days"},
		{"outfitting_age_days", "max_age_days"},
	}...)
	add("find_bodies", [][2]string{
		{"name", "body_name"},
		{"type", "body_type"},
		{"updated_at", "updated_after"},
		{"age_days", "updated_after"},
		{"system", "reference_system_only"},
		{"subtype", "subtypes"},
		{"distance_ly", "max_distance_ly"},
		{"arrival_ls", "max_arrival_ls"},
		{"gravity_g", "max_gravity_g"},
		{"atmosphere", "atmospheres"},
		{"materials.name", "materials"},
		{"materials.percent", "materials"},
		{"signals.kind", "signals"},
		{"signals.count", "signals"},
		{"rings.type", "ring_types"},
		{"rings.hotspots.mineral", "ring_hotspots"},
		{"rings.hotspots.count", "ring_hotspots"},
		{"landable", "landable"},
		{"volcanism", "volcanism"},
		{"genera", "genera"},
		{"system_power_state", "system_power_state"},
		{"system_controlling_power", "system_controlling_power"},
	}...)
	add("find_stars", [][2]string{
		{"name", "star_name"},
		{"spectral_class", "spectral_class"},
		{"luminosity_class", "luminosity_class"},
		{"updated_at", "updated_after"},
		{"age_days", "updated_after"},
		{"system", "reference_system_only"},
		{"kind", "kinds"},
		{"subtype", "kinds"},
		{"scoopable", "kinds"},
		{"main_star", "main_star_only"},
		{"distance_ly", "max_distance_ly"},
		{"arrival_ls", "max_arrival_ls"},
	}...)
	add("find_systems", [][2]string{
		{"name", "reference_system_only"},
		{"distance_ly", "max_distance_ly"},
		{"population", "min_population"},
		{"factions.name", "factions_present"},
		{"factions.state", "faction_states"},
		{"factions.controls_system", "controlling_faction"},
		{"factions.influence_percent", "min_faction_influence_percent"},
		{"factions.government", "faction_government"},
		{"factions.allegiance", "faction_allegiance"},
		{"conflict_progress.power", "powers"},
		{"matching_stations", "station_service"},
		{"matching_station.name", "station_name"},
		{"matching_station.arrival_ls", "max_station_arrival_ls"},
		{"matching_station.largest_pad", "station_large_pad_only"},
		{"allegiance", "allegiance"},
		{"security", "security"},
		{"government", "government"},
		{"primary_economy", "primary_economy"},
		{"controlling_faction", "controlling_faction"},
		{"controlling_power", "controlling_power"},
		{"powers", "powers"},
		{"power_state", "power_state"},
		{"pledge_role", "pledge_role"},
		{"power_control_percent", "min_power_control_percent"},
		{"power_reinforcement", "min_power_reinforcement"},
		{"power_undermining", "min_power_undermining"},
		{"updated_at", "updated_after"},
		{"age_hours", "updated_after"},
	}...)
	return out
}

// TestRowFieldsHaveFilters holds the owner's standing rule for the six
// searches: every field a row can show has an argument that filters on it,
// in the table above, or a reason in docs/features.md, and never both. Each
// tool is a subtest. The other subtests show the check fail on made-up
// schemas, so that it cannot pass by checking nothing.
func TestRowFieldsHaveFilters(t *testing.T) {
	arguments := rowFieldArguments()
	reasons := readReasons(t)
	for _, a := range arguments {
		if filteredTools[a.tool] == "" {
			t.Errorf("the table names %s of %s, which is none of the six searches", a.field, a.tool)
		}
	}
	for _, r := range reasons {
		if filteredTools[r.tool] == "" {
			t.Errorf("%s gives a reason for %s of %s, which is none of the six searches", featuresDocument, r.field, r.tool)
		}
	}

	listed := map[string]toolContract{}
	for _, tool := range listTools(t, mcptest.Connect(t, newServer(t), mcptest.Newest)) {
		listed[tool.Name] = toolContract{InputSchema: asJSON(t, tool.InputSchema), OutputSchema: asJSON(t, tool.OutputSchema)}
		if strings.HasPrefix(tool.Name, "find_") && filteredTools[tool.Name] == "" {
			t.Errorf("%s is a search the rule does not cover", tool.Name)
		}
	}
	for _, tool := range slices.Sorted(maps.Keys(filteredTools)) {
		t.Run(tool, func(t *testing.T) {
			contract, ok := listed[tool]
			if !ok {
				t.Fatalf("the server does not offer %s", tool)
			}
			for _, problem := range rowFieldProblems(t, tool, contract, filteredTools[tool], arguments, reasons) {
				t.Error(problem)
			}
		})
	}

	// A made-up search with a field at each depth: size and the parts' two
	// have an argument, and the note of a part's labels has a reason.
	const madeUp = "find_examples"
	var contract toolContract
	if err := json.Unmarshal([]byte(`{
		"inputSchema": {"type": "object", "properties": {"max_size": {"type": "integer"}, "parts": {"type": "array"}}},
		"outputSchema": {"type": "object", "properties": {
			"page": {"type": "integer"},
			"examples": {"type": ["null", "array"], "items": {"type": "object", "properties": {
				"size": {"type": "integer"},
				"parts": {"type": "array", "items": {"type": "object", "properties": {
					"names": {"type": "array", "items": {"type": "string"}},
					"label": {"type": "object", "properties": {"note": {"type": "string"}}}
				}}}
			}}}
		}}
	}`), &contract); err != nil {
		t.Fatal(err)
	}
	rightArguments := []fieldArgument{{madeUp, "size", "max_size"}, {madeUp, "parts.names", "parts"}}
	rightReasons := []fieldReason{{madeUp, "parts.label.note", "Spansh cannot: it ignores it."}}
	withNote := func(why string) []fieldReason {
		return []fieldReason{{madeUp, "parts.label.note", why}}
	}
	if got := rowFieldProblems(t, madeUp, contract, "examples", rightArguments, rightReasons); len(got) != 0 {
		t.Fatalf("the check finds fault with right entries, so what follows shows nothing: %q", got)
	}
	type wrong struct {
		name      string
		arguments []fieldArgument
		reasons   []fieldReason
		want      string // the start of the one problem found
	}
	for _, group := range []struct {
		name  string
		cases []wrong
	}{
		{"a_field_with_no_entry_fails", []wrong{
			{"at_the_top", rightArguments[1:], rightReasons, "size has no entry"},
			{"below", rightArguments, nil, "parts.label.note has no entry"},
			{"entry_of_another_tool", append([]fieldArgument{{"find_others", "size", "max_size"}}, rightArguments[1:]...), rightReasons, "size has no entry"},
		}},
		{"a_field_with_two_entries_fails", []wrong{
			{"an_argument_and_a_reason", rightArguments, append(withNote("Spansh cannot: it ignores it."), fieldReason{madeUp, "size", "Spansh cannot: it ignores it."}), "size has 2 entries"},
			{"two_arguments", append([]fieldArgument{{madeUp, "size", "parts"}}, rightArguments...), rightReasons, "size has 2 entries"},
			{"two_reasons", rightArguments, append(withNote("The server's own: a count."), rightReasons...), "parts.label.note has 2 entries"},
		}},
		{"an_entry_with_no_field_fails", []wrong{
			{"an_argument", append([]fieldArgument{{madeUp, "weight", "max_size"}}, rightArguments...), rightReasons, "weight has an entry, and no row has it"},
			{"a_reason", rightArguments, append([]fieldReason{{madeUp, "weight", "The server's own: a count."}}, rightReasons...), "weight has an entry, and no row has it"},
			{"a_list_of_objects", append([]fieldArgument{{madeUp, "parts", "parts"}}, rightArguments...), rightReasons, "parts has an entry, and no row has it"},
		}},
		{"an_argument_the_tool_lacks_fails", []wrong{
			{"another_name", []fieldArgument{{madeUp, "size", "min_size"}, rightArguments[1]}, rightReasons, "size is given the argument min_size, which the tool does not take"},
		}},
		{"a_reason_with_no_opening_fails", []wrong{
			{"none", rightArguments, withNote("Nobody asked."), "parts.label.note has a reason with none of the openings"},
			{"empty", rightArguments, withNote(""), "parts.label.note has a reason with none of the openings"},
			{"the_opening_alone", rightArguments, withNote("Spansh cannot:"), "parts.label.note has a reason with none of the openings"},
			{"the_opening_later", rightArguments, withNote("Here Spansh cannot: it ignores it."), "parts.label.note has a reason with none of the openings"},
		}},
		{"not_built_is_no_reason", []wrong{
			{"nobody_asked", rightArguments, withNote("Not built yet: nobody asked."), "parts.label.note has a reason with none of the openings"},
			{"it_costs_text", rightArguments, withNote("Not built: it costs text."), "parts.label.note has a reason with none of the openings"},
			{"spansh_can", rightArguments, withNote("Not built yet: Spansh can filter on it."), "parts.label.note has a reason with none of the openings"},
		}},
		{"the_sorts_own_for_another_field_fails", []wrong{
			{"a_field_below", rightArguments, withNote("The sort's own: what the row was sorted by."), "parts.label.note has a reason with none of the openings"},
			{"a_field_at_the_top", rightArguments[1:], append([]fieldReason{{madeUp, "size", "The sort's own: what the row was sorted by."}}, rightReasons...), "size has a reason with none of the openings"},
		}},
	} {
		t.Run(group.name, func(t *testing.T) {
			for _, c := range group.cases {
				t.Run(c.name, func(t *testing.T) {
					got := rowFieldProblems(t, madeUp, contract, "examples", c.arguments, c.reasons)
					if len(got) != 1 || !strings.HasPrefix(got[0], c.want) {
						t.Errorf("the check finds %q, want one problem that starts %q", got, c.want)
					}
				})
			}
		})
	}

	// A made-up search whose rows show what they were sorted by.
	var sorted toolContract
	if err := json.Unmarshal([]byte(`{
		"inputSchema": {"type": "object", "properties": {"max_size": {"type": "integer"}}},
		"outputSchema": {"type": "object", "properties": {"examples": {"type": "array", "items": {"type": "object", "properties": {
			"size": {"type": "integer"},
			"sort_value": {"description": "of any type"}
		}}}}}
	}`), &sorted); err != nil {
		t.Fatal(err)
	}
	t.Run("the_sorts_own", func(t *testing.T) {
		for _, c := range []struct {
			name, why string
			want      string // the start of the one problem found, "" for none
		}{
			{"accepted_for_sort_value", "The sort's own: what the row was sorted by.", ""},
			{"no_opening_for_sort_value", "What the row was sorted by.", "sort_value has a reason with none of the openings"},
			{"the_opening_alone_for_sort_value", "The sort's own:", "sort_value has a reason with none of the openings"},
		} {
			t.Run(c.name, func(t *testing.T) {
				got := rowFieldProblems(t, madeUp, sorted, "examples", rightArguments[:1], []fieldReason{{madeUp, sortValueField, c.why}})
				switch {
				case c.want == "" && len(got) != 0:
					t.Errorf("the check finds %q, want nothing", got)
				case c.want != "" && (len(got) != 1 || !strings.HasPrefix(got[0], c.want)):
					t.Errorf("the check finds %q, want one problem that starts %q", got, c.want)
				}
			})
		}
	})
}

// rowFieldProblems returns what is wrong with the entries of one tool, or
// nothing: a field of its rows, the list under rows in its answer, with no
// entry or with more than one; an entry whose field no row has; an argument
// its input lacks; and a reason with none of the openings its field can have
// (openingsFor). An entry of
// another tool is none of this one's.
func rowFieldProblems(t *testing.T, tool string, contract toolContract, rows string, arguments []fieldArgument, reasons []fieldReason) []string {
	t.Helper()
	fields, err := rowFields(contract.OutputSchema, rows)
	if err != nil {
		t.Fatalf("%s: %v", tool, err)
	}
	takes := properties(contract.InputSchema)

	var problems []string
	entries := map[string]int{}
	for _, a := range arguments {
		if a.tool != tool {
			continue
		}
		entries[a.field]++
		if _, ok := takes[a.argument]; !ok {
			problems = append(problems, fmt.Sprintf("%s is given the argument %s, which the tool does not take", a.field, a.argument))
		}
	}
	for _, r := range reasons {
		if r.tool != tool {
			continue
		}
		entries[r.field]++
		openings := openingsFor(r.field)
		if !slices.ContainsFunc(openings, func(o string) bool { return strings.HasPrefix(r.why, o) }) {
			problems = append(problems, fmt.Sprintf("%s has a reason with none of the openings %q: %q", r.field, openings, r.why))
		}
	}
	for _, field := range fields {
		switch n := entries[field]; {
		case n == 0:
			problems = append(problems, fmt.Sprintf("%s has no entry: name the argument that filters on it in rowFieldArguments, or say why none does under %q in %s", field, reasonsHeading, featuresDocument))
		case n > 1:
			problems = append(problems, fmt.Sprintf("%s has %d entries in rowFieldArguments and %s, want one", field, n, featuresDocument))
		}
	}
	for _, field := range slices.Sorted(maps.Keys(entries)) {
		if !slices.Contains(fields, field) {
			problems = append(problems, fmt.Sprintf("%s has an entry, and no row has it", field))
		}
	}
	return problems
}

// rowFields returns the fields at the ends of the row's schema, sorted: the
// row is an entry of the list under rows in the output schema.
func rowFields(output any, rows string) ([]string, error) {
	list, ok := properties(output)[rows].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the answer has no property %s", rows)
	}
	if list["items"] == nil {
		return nil, fmt.Errorf("%s is no list", rows)
	}
	fields, err := schemaEnds(list, "")
	slices.Sort(fields)
	return fields, err
}

// schemaEnds returns the path of every end at or below schema, which stands
// at path. An object, or a list of objects, is no end: its own properties
// are. It refuses a schema that says what it holds in a way it does not
// follow, and an object with no property, rather than miss a field.
func schemaEnds(schema any, path string) ([]string, error) {
	s, ok := schema.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("the schema of %q is %T, want an object", path, schema)
	}
	for _, keyword := range []string{"$ref", "allOf", "anyOf", "oneOf"} {
		if _, ok := s[keyword]; ok {
			return nil, fmt.Errorf("the schema of %q has %s, which this test does not follow", path, keyword)
		}
	}
	if items, ok := s["items"]; ok {
		return schemaEnds(items, path)
	}
	below := properties(s)
	if len(below) == 0 {
		if path == "" || hasType(s, "object") {
			return nil, fmt.Errorf("the schema of %q is of an object and names no property", path)
		}
		return []string{path}, nil
	}
	var out []string
	for name, property := range below {
		at := name
		if path != "" {
			at = path + "." + name
		}
		ends, err := schemaEnds(property, at)
		if err != nil {
			return nil, err
		}
		out = append(out, ends...)
	}
	return out, nil
}

// properties returns the properties a schema names, nil when it names none.
func properties(schema any) map[string]any {
	s, _ := schema.(map[string]any)
	p, _ := s["properties"].(map[string]any)
	return p
}

// hasType reports whether a schema allows the JSON type name.
func hasType(schema map[string]any, name string) bool {
	if types, ok := schema["type"].([]any); ok {
		return slices.Contains(types, any(name))
	}
	return schema["type"] == name
}

// codeNames is a cell of a table that holds nothing but names in backquotes,
// parted by commas; codeName is one of them.
var (
	codeNames = regexp.MustCompile("^`[a-z_.]+`(, `[a-z_.]+`)*$")
	codeName  = regexp.MustCompile("`([a-z_.]+)`")
)

// readReasons reads the table of docs/features.md that says why no argument
// filters on a row field. A row of it stands for each of its tools with each
// of its fields.
func readReasons(t *testing.T) []fieldReason {
	t.Helper()
	sections := strings.Split(readDocument(t, featuresDocument), "\n## "+reasonsHeading+"\n")
	if len(sections) != 2 {
		t.Fatalf("%s has the heading %q %d times, want once", featuresDocument, reasonsHeading, len(sections)-1)
	}
	section, _, _ := strings.Cut(sections[1], "\n## ")
	var rows []string
	for _, line := range strings.Split(section, "\n") {
		if strings.HasPrefix(line, "|") {
			rows = append(rows, line)
		}
	}
	if len(rows) < 3 || rows[0] != "| Tools | Row fields | Why |" || rows[1] != "|---|---|---|" {
		t.Fatalf("the section %q of %s does not hold the table of tools, row fields and why", reasonsHeading, featuresDocument)
	}
	var out []fieldReason
	for _, row := range rows[2:] {
		cells := strings.Split(strings.Trim(row, "|"), "|")
		if len(cells) != 3 {
			t.Fatalf("a row of the section %q of %s has %d cells, want 3: %s", reasonsHeading, featuresDocument, len(cells), row)
		}
		tools, fields := strings.TrimSpace(cells[0]), strings.TrimSpace(cells[1])
		if !codeNames.MatchString(tools) || !codeNames.MatchString(fields) {
			t.Fatalf("a row of the section %q of %s names its tools or fields otherwise than in backquotes, parted by commas: %s", reasonsHeading, featuresDocument, row)
		}
		for _, tool := range codeName.FindAllStringSubmatch(tools, -1) {
			for _, field := range codeName.FindAllStringSubmatch(fields, -1) {
				out = append(out, fieldReason{tool: tool[1], field: field[1], why: strings.TrimSpace(cells[2])})
			}
		}
	}
	return out
}
