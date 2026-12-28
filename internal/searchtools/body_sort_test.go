package searchtools_test

import (
	"fmt"
	"maps"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of the order of find_bodies and find_stars: which
// orders each takes, what a row shows of them, what is refused, the hint for an
// order nothing found has a value for, and every text word for word. What sorted
// searches share is held by sort_test.go.

// recordSearch is one of the two searches over a record of a body, with what
// the tests of both need of it.
type recordSearch struct {
	tool, rows, one string
	// answering returns a searcher whose page has one row, sorted by v, and
	// says whether anything found has a value.
	answering func(v search.SortValue, noneFound bool) *fakeSearcher
}

func recordSearches() []recordSearch {
	return []recordSearch{
		{findBodies, "bodies", "body", func(v search.SortValue, noneFound bool) *fakeSearcher {
			p := bodiesPage()
			p.Bodies, p.Total, p.Page = p.Bodies[:1], 1, 0
			p.Bodies[0].SystemPowerState, p.Bodies[0].SortValue = search.PowerStateStronghold, v
			p.NoSortValueFound = noneFound
			return &fakeSearcher{bodyPage: p}
		}},
		{findStars, "stars", "star", func(v search.SortValue, noneFound bool) *fakeSearcher {
			p := starsPage()
			p.Stars, p.Total, p.Page = p.Stars[:1], 1, 0
			p.Stars[0].SortValue = v
			p.NoSortValueFound = noneFound
			return &fakeSearcher{starPage: p}
		}},
	}
}

// answer calls the search from Sol with args for a page of one row sorted by v,
// and returns the answer's text, the answer and its row.
func (s recordSearch) answer(t *testing.T, args map[string]any, v search.SortValue, noneFound bool) (text string, got, row map[string]any) {
	t.Helper()
	cs, _ := connect(t, s.answering(v, noneFound), fixedNow)
	all := map[string]any{"reference_system": "Sol"}
	maps.Copy(all, args)
	text, got = mcptest.Answer(t, callTool(t, cs, s.tool, all))
	rows, _ := got[s.rows].([]any)
	if len(rows) != 1 {
		t.Fatalf("the answer has %d rows, want 1: %s", len(rows), text)
	}
	return text, got, rows[0].(map[string]any)
}

// TestBodySortArguments checks that sort_by of each tool is an enum of its own
// search's list and of no other.
func TestBodySortArguments(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, c := range []struct {
		tool   string
		orders []any
		count  int
	}{
		{findBodies, anyStrings(search.AllBodyOrders()), 51},
		{findStars, anyStrings(search.AllStarOrders()), 35},
	} {
		t.Run(c.tool, func(t *testing.T) {
			by := viewOf(t, listedToolNamed(t, cs, c.tool).InputSchema).Properties["sort_by"]
			if len(by.Enum) != c.count || !reflect.DeepEqual(by.Enum, c.orders) {
				t.Errorf("sort_by offers %d orders, %v; want the %d of search, %v", len(by.Enum), by.Enum, c.count, c.orders)
			}
		})
	}
	// An order bodies alone have is refused by the schema of find_stars.
	for _, by := range []search.BodyOrder{search.BodyOrderGravity, search.BodyOrderType, search.BodyOrderMaterialPercent} {
		t.Run("find_stars_refuses_"+string(by), func(t *testing.T) {
			f := answering("Sol")
			cs, _ := connect(t, f, fixedNow)
			if !refusedCall(t, cs, findStars, map[string]any{"reference_system": "Sol", "sort_by": string(by), "sort_direction": "ascending"}) {
				t.Errorf("sort_by %s is accepted", by)
			}
			if asked := f.startsOf(); len(asked) != 0 {
				t.Errorf("the searcher was asked %v, want nothing", asked)
			}
		})
	}
}

// TestBodySortRefusals checks the words of each refusal of an order in both
// tools, and that such a call, naming no system, asks for no player's system and
// no search.
func TestBodySortRefusals(t *testing.T) {
	needsName := func(by string) string {
		return `The argument sort_by has the value "` + by + `", which needs sort_name, which says which one to sort by. ` +
			"Give sort_name too and call again; its text in the tool's input schema says what it names."
	}
	takesNone := func(by string) string {
		return `The argument sort_by has the value "` + by + `", which takes no sort_name, whether it was given or is the default. ` +
			"Leave sort_name out, or give sort_by an order that takes one, and call again."
	}
	type refusal struct {
		name string
		args map[string]any
		want string
	}
	shared := []refusal{
		{"an_order_with_no_direction", map[string]any{"sort_by": "surface_temperature_k"}, noDirectionRefusal("surface_temperature_k")},
		{"ring_hotspots_with_no_name", ordered(search.BodyOrderRingHotspots, search.SortDescending), needsName("ring_hotspots")},
		{"a_name_beside_another_order", map[string]any{"sort_by": "surface_temperature_k", "sort_direction": "descending", "sort_name": "Painite"},
			takesNone("surface_temperature_k")},
		{"a_name_with_no_order", map[string]any{"sort_name": "Painite"}, takesNone("distance")},
	}
	for _, tool := range []string{findBodies, findStars} {
		for _, c := range shared {
			t.Run(tool+"/"+c.name, func(t *testing.T) { refusedBeforeAsking(t, tool, c.args, c.want) })
		}
	}
	for _, by := range []search.BodyOrder{search.BodyOrderMaterialPercent, search.BodyOrderAtmospherePercent, search.BodyOrderSolidPercent, search.BodyOrderSignalsOfKind} {
		t.Run(findBodies+"/"+string(by)+"_with_no_name", func(t *testing.T) {
			refusedBeforeAsking(t, findBodies, ordered(by, search.SortDescending), needsName(string(by)))
		})
	}

	t.Run("an_unknown_part_of_the_solid_body", func(t *testing.T) {
		got := refusalOf(t, findBodies, map[string]any{
			"reference_system": "Sol", "sort_by": "solid_percent", "sort_direction": "descending", "sort_name": "Kryptonite",
		}, refused(&search.UnknownNameError{Vocabulary: search.VocabSolidPart, Name: "Kryptonite", Listed: []string{"Ice", "Metal", "Rock"}, ListSize: 3}))
		want := `No part of a solid body is named "Kryptonite", and no name Spansh lists is close to it. ` + closeMeansText +
			` Every part of a solid body Spansh lists, 3 names: "Ice", "Metal", "Rock". ` + refusalEndOne
		if got != want {
			t.Errorf("refusal = %q\nwant      %q", got, want)
		}
	})

	// The error for a field Spansh no longer lists is the shared one.
	for _, tool := range []string{findBodies, findStars} {
		t.Run(tool+"/a_field_spansh_no_longer_lists", func(t *testing.T) {
			cs, _ := connect(t, &fakeSearcher{err: &search.SourceOrderMissingError{
				SourceContractError: search.SourceContractError{Source: "spansh", Detail: "gone"},
				List:                "bodies sortable_fields", Order: "age_million_years", Field: "age",
			}}, fixedNow)
			args := ordered(search.BodyOrderAge, search.SortDescending)
			args["reference_system"] = "Sol"
			const want = `Spansh's list of the fields this search can be sorted by no longer holds "age", which sort_by age_million_years stands for: ` +
				`Spansh has probably renamed it. No search was made. ` +
				`This server must be updated before it can sort by age_million_years again; tell the user. ` +
				`A search by another order, or with no sort_by, can still be made.`
			if got := errorResultText(t, callTool(t, cs, tool, args)); got != want {
				t.Errorf("text = %q\nwant   %q", got, want)
			}
		})
	}
}

// TestBodySortValue checks what sort_value shows of each kind of value on a row
// of each tool, and that it is absent where Spansh has none, by distance and in
// a search with no order.
func TestBodySortValue(t *testing.T) {
	cet := time.FixedZone("CET", 3600)
	at := time.Date(2026, 12, 27, 10, 26, 50, 0, cet)
	type shown struct {
		name  string
		args  map[string]any
		value search.SortValue
		want  any // nil when absent
	}
	shared := []shown{
		{"a_number", ordered(search.BodyOrderAxisTilt, search.SortAscending), search.SortNumber(-12.5830126), -12.5830126},
		{"zero", ordered(search.BodyOrderOrbitalEccentricity, search.SortAscending), search.SortNumber(0), 0.0},
		{"spanshs_word", ordered(search.BodyOrderSystemPowerState, search.SortDescending), search.SortWord("Stronghold"), "Stronghold"},
		{"a_time", ordered(search.BodyOrderUpdatedAt, search.SortDescending), search.SortTime(at), "2026-12-27T09:26:50Z"},
		{"no_value", ordered(search.BodyOrderSolarMasses, search.SortDescending), search.SortValue{}, nil},
		{"by_distance", ordered(search.BodyOrderDistance, search.SortDescending), search.SortValue{}, nil},
		{"no_order", nil, search.SortValue{}, nil},
	}
	own := map[string][]shown{findBodies: {
		{"the_time_of_the_signals", ordered(search.BodyOrderSignalsUpdatedAt, search.SortDescending), search.SortTime(at), "2026-12-27T09:26:50Z"},
		{"a_true_0_of_credits", ordered(search.BodyOrderLandmarkValue, search.SortAscending), search.SortNumber(0), 0.0},
	}}
	for _, s := range recordSearches() {
		for _, c := range slices.Concat(shared, own[s.tool]) {
			t.Run(s.tool+"/"+c.name, func(t *testing.T) {
				_, _, row := s.answer(t, c.args, c.value, false)
				v, present := row["sort_value"]
				if present != (c.want != nil) || v != c.want {
					t.Errorf("sort_value = %v (present %t), want %v", v, present, c.want)
				}
				// The row's own word is the server's, whatever it was sorted by.
				if s.tool == findBodies && row["system_power_state"] != "stronghold" {
					t.Errorf("system_power_state = %v, want stronghold", row["system_power_state"])
				}
			})
		}
	}

	// A row sorted by what nobody filtered on shows the value and nothing more.
	for name, args := range map[string]map[string]any{
		"a_material_not_asked_for": {"sort_by": "material_percent", "sort_direction": "descending", "sort_name": "Polonium"},
		"hotspots_not_asked_for":   {"sort_by": "ring_hotspots", "sort_direction": "descending", "sort_name": "Painite"},
	} {
		t.Run(findBodies+"/"+name, func(t *testing.T) {
			_, _, row := recordSearches()[0].answer(t, args, search.SortNumber(3), false)
			if row["sort_value"] != 3.0 {
				t.Errorf("sort_value = %v, want 3", row["sort_value"])
			}
			for _, prop := range []string{"materials", "rings", "rings_omitted"} {
				if v, ok := row[prop]; ok {
					t.Errorf("the row has %s %v, which nobody asked for", prop, v)
				}
			}
		})
	}
}

// TestBodyNoSortValueHint checks that the hint says that nothing found has a
// value for the order, with the name of an order that takes one, when search
// says so of the page, and only then.
func TestBodyNoSortValueHint(t *testing.T) {
	for _, s := range recordSearches() {
		sentence := func(order string) string {
			return fmt.Sprintf("Spansh has no value for %s for any %s it found for this search, so the rows are in no order of it.", order, s.one)
		}
		t.Run(s.tool+"/names_the_order", func(t *testing.T) {
			_, got, _ := s.answer(t, ordered(search.BodyOrderSolarMasses, search.SortDescending), search.SortValue{}, true)
			if want := sentence("solar_masses"); got["hint"] != want {
				t.Errorf("hint = %v\nwant   %v", got["hint"], want)
			}
		})
		t.Run(s.tool+"/names_the_mineral", func(t *testing.T) {
			args := ordered(search.BodyOrderRingHotspots, search.SortDescending)
			args["sort_name"] = " Painite "
			_, got, _ := s.answer(t, args, search.SortValue{}, true)
			if want := sentence("ring_hotspots of Painite"); got["hint"] != want {
				t.Errorf("hint = %v\nwant   %v", got["hint"], want)
			}
		})
		t.Run(s.tool+"/not_said_by_search", func(t *testing.T) {
			// As on a later page, whose rows alone show no value.
			_, got, _ := s.answer(t, ordered(search.BodyOrderSolarMasses, search.SortDescending), search.SortValue{}, false)
			if hint, ok := got["hint"]; ok {
				t.Errorf("hint = %v, want none", hint)
			}
		})
	}
}

// The texts of the order of the two tools, word for word. The first is how each
// sort_by starts, in the words of the other searches; each goes on with what is
// true of its own orders.
const (
	bodySortStart = "The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. " +
		"Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. "
	bodySortRows = "Rows for which Spansh has no value stand last in both directions. Rows with the same value are nearest first. "
	bodySortEnd  = "updated_at is when Spansh's record was updated, not when a player was there. " +
		"Keep sort_by, sort_direction and sort_name the same from page to page: a later page asked with another order skips or repeats rows."
	bodySortWords       = "Words are in the order of Spansh's own words, character by character, capitals before small letters: "
	synchronicityText   = "orbital_synchronicity_days is the size of the difference between the orbital and the rotational period. "
	creditsText         = "The values in credits are Spansh's own figures. "
	oneRingHotspotsText = "ring_hotspots is the count of the mineral's hotspots in one ring: " +
		"ascending goes by the ring with the fewest and descending by the ring with the most, "

	starsSortByText = bodySortStart +
		"ring_hotspots needs sort_name too. " +
		"A sort adds no ring and no belt to a row: sort_value holds what the row was sorted by. " +
		bodySortRows +
		"A star with several rings or belts is placed by its lowest value when ascending and by its highest when descending. " +
		oneRingHotspotsText + "and a ring for which Spansh lists none of the mineral does not count. " +
		synchronicityText + creditsText + bodySortWords +
		"so spectral_class and luminosity_class go by the word and not by heat or brightness, " +
		"and the hottest stars are asked for with surface_temperature_k, descending. " +
		"The system_ orders are of the star's system, and system is its name. " + bodySortEnd

	bodySortNameRead = "ignoring case, spaces and punctuation; a name the list lacks is refused, and the refusal gives the names to choose from."
	bodiesSortName   = "The one thing that sort_by goes by, by its name, for the five orders that need it; no other order takes it. " +
		"material_percent: a raw material, for example Polonium. " +
		"atmosphere_percent: a gas of the atmosphere, for example Carbon dioxide. " +
		"solid_percent: a part of the solid body, which is Ice, Metal or Rock. " +
		"signals_of_kind: a kind of surface signal, for example Geological or Planetary Mining Location. " +
		"ring_hotspots: a mineral, for example Painite. " +
		"It is matched against Spansh's list for that order, " + bodySortNameRead
	starsSortName = "The mineral that sort_by ring_hotspots goes by, by its name, for example Painite. " +
		"That order needs it, and no other order takes it. " +
		"It is matched against Spansh's list of ring hotspot minerals, " + bodySortNameRead
)

// bodiesSortByText is the text of find_bodies' sort_by, with the allowance of the
// orders by a share as the domain has it.
var bodiesSortByText = bodySortStart +
	"material_percent, atmosphere_percent, solid_percent, signals_of_kind and ring_hotspots need sort_name too. " +
	"A sort adds no material and no ring to a row: sort_value holds what the row was sorted by. " +
	bodySortRows +
	"The three shares, material_percent, atmosphere_percent and solid_percent, are ordered by a rounded value, " +
	fmt.Sprintf("so two that differ by less than %v can stand either way. ", search.ShareAllowance) +
	"A few of Spansh's records give a part of the solid body a share above 100, which is impossible, " +
	"and a descending sort by solid_percent puts those first. " +
	"signals_of_kind is the count of one kind of surface signal, " +
	"and signal_count that of every surface signal of the body, kinds a row does not list among them. " +
	"A body with several rings or belts is placed by its lowest value when ascending and by its highest when descending. " +
	oneRingHotspotsText + "whichever rings the search asked about, and a ring for which Spansh lists none of the mineral does not count. " +
	synchronicityText + creditsText + bodySortWords +
	"so reserve_level, spectral_class and luminosity_class go by the word and not by rank or heat, " +
	"and the hottest stars are asked for with surface_temperature_k, descending. " +
	"The system_ orders are of the body's system, and system is its name. " + bodySortEnd

// TestBodySortTexts holds every text of the order word for word in both tools;
// that each text of sort_by and sort_name names every order that takes a name;
// that no text of find_stars on its order names an order it lacks; and what each
// description says of the order and of rings.
func TestBodySortTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, c := range []struct{ tool, rows, sortBy, sortName, found string }{
		{findBodies, "bodies", bodiesSortByText, bodiesSortName, "The bodies found, "},
		{findStars, "stars", starsSortByText, starsSortName, "The stars found, "},
	} {
		tool := listedToolNamed(t, cs, c.tool)
		in, out := propertyTexts(t, tool), schemaTexts(t, tool.OutputSchema)
		for _, text := range []struct{ name, got, want string }{
			{"sort_by", in["sort_by"], c.sortBy},
			{"sort_direction", in["sort_direction"], sortDirectionText},
			{"sort_name", in["sort_name"], c.sortName},
			{"sort_value", out[c.rows+".sort_value"], sortValueText},
			{"rows", out[c.rows], c.found + "in the order asked for, nearest first when the call asks for none. Empty when nothing matched."},
		} {
			t.Run(c.tool+"/"+text.name, func(t *testing.T) {
				if text.got != text.want {
					t.Errorf("text = %q\nwant   %q", text.got, text.want)
				}
			})
		}
		t.Run(c.tool+"/description", func(t *testing.T) {
			if !strings.Contains(tool.Description, "nearest first or by sort_by, such as ") {
				t.Errorf("the description does not name sort_by: %q", tool.Description)
			}
			if n := len(tool.Description); n >= 4000 {
				t.Errorf("the description is %d bytes, want under 4000", n)
			}
		})
	}

	// names reports whether text holds order as a word of its own.
	names := func(text, order string) bool {
		return regexp.MustCompile(`(^|[^a-z_])` + regexp.QuoteMeta(order) + `($|[^a-z_])`).MatchString(text)
	}
	// plainWord reports whether order is an English word too, such as name, which
	// a text can hold and mean no order.
	plainWord := func(order string) bool { return !strings.Contains(order, "_") }
	t.Run("the_orders_that_take_a_name", func(t *testing.T) {
		bodies, stars := propertyTexts(t, listedToolNamed(t, cs, findBodies)), propertyTexts(t, listedToolNamed(t, cs, findStars))
		for _, o := range search.AllBodyOrders() {
			if o.NameVocabulary() != "" && (!names(bodies["sort_by"], string(o)) || !names(bodies["sort_name"], string(o))) {
				t.Errorf("%s takes a name, and sort_by or sort_name of find_bodies does not name it", o)
			}
			if o.NameVocabulary() == "" && !plainWord(string(o)) && names(bodies["sort_name"], string(o)) {
				t.Errorf("sort_name of find_bodies names %s, which takes no name", o)
			}
		}
		for _, o := range search.AllStarOrders() {
			if got, want := names(stars["sort_name"], string(o)), o.NameVocabulary() != ""; got != want && !plainWord(string(o)) {
				t.Errorf("sort_name of find_stars names %s: %t, want %t", o, got, want)
			}
		}
	})
	t.Run("find_stars_names_no_order_it_lacks", func(t *testing.T) {
		tool := listedToolNamed(t, cs, findStars)
		in, lacked := propertyTexts(t, tool), 0
		for _, o := range search.AllBodyOrders() {
			if slices.Contains(search.AllStarOrders(), search.StarOrder(o)) {
				continue
			}
			lacked++
			for _, prop := range []string{"sort_by", "sort_direction", "sort_name"} {
				if names(in[prop], string(o)) {
					t.Errorf("the text of %s names %s, which find_stars does not offer: %q", prop, o, in[prop])
				}
			}
		}
		if lacked != 16 {
			t.Errorf("find_stars lacks %d orders of find_bodies, want 16", lacked)
		}
	})
	t.Run("find_stars_sends_filters_on_rings_to_find_bodies", func(t *testing.T) {
		d := listedToolNamed(t, cs, findStars).Description
		if strings.Contains(d, "Rings and ring hotspots are not searched here") {
			t.Errorf("the description still says rings are not searched: %q", d)
		}
		const want = "find_stars has no filter on rings or ring hotspots, and no row shows them: " +
			"find_bodies filters on them and shows those asked about, and its results include stars, such as brown dwarfs with rings. " +
			"sort_by can still order stars by their rings. "
		if strings.Count(d, want) != 1 {
			t.Errorf("the description does not hold, once, %q: %q", want, d)
		}
	})
}
