package searchtools_test

import (
	"maps"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of the order and of the visit figures of the three
// station searches: which arguments each takes, what a row shows of them, what
// is refused, the hint for an order nothing found has a value for, and every
// text word for word. What sorted searches share is held by sort_test.go, and
// what visits asks for by TestSharedStationFilters.

// ordered returns the arguments of an order in a direction.
func ordered[O ~string](by O, d search.SortDirection) map[string]any {
	return map[string]any{"sort_by": string(by), "sort_direction": string(d)}
}

// TestStationSortArguments checks which orders each station search offers, all
// from package search, that each takes the arguments of an order and visits,
// that what a call gives reaches the query, and that station_market takes and
// shows none of it.
func TestStationSortArguments(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for tool, want := range map[string]struct {
		market bool
		orders int
	}{
		findStations: {false, 43}, findCommodityMarkets: {true, 45}, findShipsAndModules: {false, 43},
	} {
		t.Run(tool, func(t *testing.T) {
			props := viewOf(t, listedToolNamed(t, cs, tool).InputSchema).Properties
			by := props["sort_by"]
			if len(by.Enum) != want.orders || !reflect.DeepEqual(by.Enum, anyStrings(search.StationSortsFor(want.market))) || by.Default != nil {
				t.Errorf("sort_by offers %d orders, %v, by default %v; want the %d of search and no default", len(by.Enum), by.Enum, by.Default, want.orders)
			}
			if d := props["sort_direction"]; !reflect.DeepEqual(d.Enum, anyStrings(search.AllSortDirections())) || d.Default != nil {
				t.Errorf("sort_direction = %+v, want search's two directions and no default", d)
			}
			if n := props["sort_name"]; n.Type != "string" || n.Enum != nil || n.Default != nil {
				t.Errorf("sort_name = %+v, want a free string with no default", n)
			}
			visits := props["visits"]
			if visits.Items == nil || !reflect.DeepEqual(visits.Items.Required, []string{"figure"}) || len(visits.Items.Properties) != 3 {
				t.Fatalf("visits = %+v, want a list of figure, min and max, the figure required", visits)
			}
			for _, end := range []string{"min", "max"} {
				p := visits.Items.Properties[end]
				if p.Minimum == nil || *p.Minimum != 0 || p.Maximum == nil || *p.Maximum != search.MaxVisits || p.Default != nil {
					t.Errorf("visits.%s = %+v, want 0 to %d with no default", end, p, search.MaxVisits)
				}
			}
		})
	}

	for _, s := range answerSearches() {
		t.Run(s.name+"/query", func(t *testing.T) {
			f := &fakeSearcher{page: s.page()}
			cs, _ := connect(t, f, fixedNow)
			mcptest.Answer(t, callTool(t, cs, s.tool, s.args(map[string]any{
				"sort_by": "economy_share", "sort_direction": "descending", "sort_name": "refinery",
			})))
			want := search.SortOrder[search.StationSort]{By: search.StationSortEconomyShare, Direction: search.SortDescending, Name: "refinery"}
			if got := f.lastQuery(t).Sort; got != want {
				t.Errorf("Sort = %+v, want %+v", got, want)
			}
		})
	}

	t.Run("find_commodity_markets/quantity_and_price", func(t *testing.T) {
		for _, by := range []search.StationSort{search.SortQuantity, search.SortPrice} {
			f := &fakeSearcher{page: marketPage()}
			cs, _ := connect(t, f, fixedNow)
			mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, marketArgs(ordered(by, search.SortDescending))))
			if got, want := f.lastQuery(t).Sort, (search.SortOrder[search.StationSort]{By: by, Direction: search.SortDescending}); got != want {
				t.Errorf("Sort = %+v, want %+v", got, want)
			}
		}
	})

	t.Run(stationMarket, func(t *testing.T) {
		tool := listedToolNamed(t, cs, stationMarket)
		props := viewOf(t, tool.InputSchema).Properties
		for _, name := range []string{"sort_by", "sort_direction", "sort_name", "visits"} {
			if _, ok := props[name]; ok {
				t.Errorf("station_market takes %s", name)
			}
		}
		for path := range schemaTexts(t, tool.OutputSchema) {
			for part := range strings.SplitSeq(path, ".") {
				if part == "sort_value" || part == "visits" {
					t.Errorf("station_market's answer has %s", path)
				}
			}
		}
	})
}

// TestStationSortValue checks what sort_value shows of each kind of value on a
// row of each search, and that it is absent where Spansh has none and for the
// two orders that need no direction.
func TestStationSortValue(t *testing.T) {
	cet := time.FixedZone("CET", 3600)
	for _, s := range answerSearches() {
		t.Run(s.name, func(t *testing.T) {
			for _, c := range []struct {
				name  string
				by    search.StationSort
				value search.SortValue
				want  string // the property as the answer writes it, "" when absent
			}{
				{"a_number", search.StationSortVisits6h, search.SortNumber(68), `"sort_value":68`},
				{"zero", search.StationSortVisits6h, search.SortNumber(0), `"sort_value":0`},
				{"decimals", search.StationSortControllingFactionInfluence, search.SortNumber(6.930000000000001), `"sort_value":6.93`},
				{"a_time", search.StationSortUpdatedAt, search.SortTime(time.Date(2026, 12, 27, 10, 26, 50, 0, cet)), `"sort_value":"2026-12-27T09:26:50Z"`},
				{"spanshs_word", search.StationSortGovernment, search.SortWord("Anarchy"), `"sort_value":"Anarchy"`},
				{"no_value", search.StationSortVisits6h, search.SortValue{}, ""},
				{"by_distance", search.SortDistance, search.SortValue{}, ""},
			} {
				t.Run(c.name, func(t *testing.T) {
					text, row := s.firstRow(t, ordered(c.by, search.SortDescending), func(st *search.Station) {
						st.Government, st.SortValue = search.GovernmentCriminal, c.value
					})
					v, present := row["sort_value"]
					if c.want == "" {
						if present {
							t.Errorf("sort_value = %v, want it absent", v)
						}
						return
					}
					// The property ends at a comma or at the end of its row.
					if !strings.Contains(text, c.want+",") && !strings.Contains(text, c.want+"}") {
						t.Errorf("the answer does not hold %s: %s", c.want, text)
					}
					// The row's own word is the server's, where it shows one.
					if want := map[bool]any{true: "criminal"}[s.tool == findStations]; row["government"] != want {
						t.Errorf("government = %v, want %v, whatever the row was sorted by", row["government"], want)
					}
				})
			}
		})
	}
	t.Run("find_commodity_markets/quantity", func(t *testing.T) {
		s := answerSearches()[1]
		_, row := s.firstRow(t, ordered(search.SortQuantity, search.SortDescending), func(st *search.Station) { st.SortValue = search.SortNumber(2000) })
		if row["sort_value"] != 2000.0 || row["quantity"] != row["sort_value"] {
			t.Errorf("sort_value, quantity = %v, %v; want 2000 twice", row["sort_value"], row["quantity"])
		}
	})
	t.Run("find_commodity_markets/price", func(t *testing.T) {
		for _, args := range []map[string]any{nil, {"sort_by": "price"}, ordered(search.SortPrice, search.SortDescending)} {
			if _, row := answerSearches()[1].firstRow(t, args, func(*search.Station) {}); row["sort_value"] != nil {
				t.Errorf("with %v sort_value = %v, want it absent", args, row["sort_value"])
			}
		}
	})
}

// TestStationSortRefusals checks the words of each refusal of an order and of a
// limit on a visit figure, in every search that can give it, and that such a
// call, naming no system, asks for no player's system and no search.
func TestStationSortRefusals(t *testing.T) {
	needsName := `The argument sort_by has the value "economy_share", which needs sort_name, which says which one to sort by. ` +
		"Give sort_name too and call again; its text in the tool's input schema says what it names."
	takesNone := func(by string) string {
		return `The argument sort_by has the value "` + by + `", which takes no sort_name, whether it was given or is the default. ` +
			"Leave sort_name out, or give sort_by an order that takes one, and call again."
	}
	limits := func(vs ...map[string]any) map[string]any {
		return map[string]any{"visits": vs}
	}
	for _, s := range answerSearches() {
		byDefault := "distance"
		if s.name == findCommodityMarkets {
			byDefault = "price"
		}
		for _, c := range []struct {
			name string
			args map[string]any
			want string
		}{
			{"an_order_with_no_direction", map[string]any{"sort_by": "visits_6h"}, noDirectionRefusal("visits_6h")},
			{"an_economy_with_no_name", ordered(search.StationSortEconomyShare, search.SortDescending), needsName},
			{"an_economy_with_a_blank_name", map[string]any{"sort_by": "economy_share", "sort_direction": "descending", "sort_name": "  "}, needsName},
			{"a_name_beside_another_order", map[string]any{"sort_by": "visits_6h", "sort_direction": "descending", "sort_name": "Refinery"}, takesNone("visits_6h")},
			{"a_name_with_no_order", map[string]any{"sort_name": "Refinery"}, takesNone(byDefault)},
			{"a_limit_with_neither_end", limits(map[string]any{"figure": "visits_6h"}),
				`The argument visits.figure has the value "visits_6h", which has neither a min nor a max, so it limits nothing. ` +
					"Give it a min, a max or both, or leave that limit out, and call again."},
			{"a_least_above_its_most", limits(map[string]any{"figure": "visits_6h", "min": 20, "max": 5}),
				leastAboveMostRefusal("visits.min", "20", "visits.max")},
			{"a_figure_given_twice", limits(map[string]any{"figure": "visits_6h", "min": 5}, map[string]any{"figure": "visits_6h", "max": 20}),
				`The argument visits.figure has the value "visits_6h", which is given more than once, and each figure takes one limit. ` +
					"Give the figure once, with its min and its max together, and call again."},
			{"a_fraction_of_a_count", limits(map[string]any{"figure": "trending_24h", "min": 1.5}, map[string]any{"figure": "visits_6h", "max": 1.5}),
				`The argument visits.max has the value "1.5", which has a fraction, and the figure it limits is a count. ` +
					"Use a whole number and call again; of the figures, trending_24h alone takes fractions."},
		} {
			t.Run(s.name+"/"+c.name, func(t *testing.T) { refusedUnasked(t, s, c.args, c.want) })
		}
	}
	t.Run("rare_goods/by_quantity", func(t *testing.T) {
		refusedUnasked(t, answerSearches()[3], ordered(search.SortQuantity, search.SortDescending),
			"With rare_goods true the search is for the stations that rare goods come from, and these arguments do not apply to it: sort_by quantity. "+
				"Leave them out and call again; to buy or sell one rare good, name it in commodity and leave rare_goods out.")
	})
	// What the schema refuses: an order of another search, one that needs a
	// commodity in a tool that takes none, and an end outside its bounds.
	for _, s := range answerSearches() {
		for name, args := range map[string]map[string]any{
			"an_unknown_order":        ordered("power_undermining", search.SortDescending),
			"an_unknown_direction":    ordered(search.StationSortVisits6h, "desc"),
			"an_end_below_0":          limits(map[string]any{"figure": "visits_6h", "min": -1}),
			"an_end_above_the_most":   limits(map[string]any{"figure": "visits_6h", "max": search.MaxVisits + 1}),
			"a_limit_with_no_figure":  limits(map[string]any{"min": 1}),
			"an_order_of_a_commodity": ordered(search.SortQuantity, search.SortDescending),
		} {
			if name == "an_order_of_a_commodity" && s.tool == findCommodityMarkets {
				continue
			}
			t.Run(s.name+"/"+name, func(t *testing.T) {
				f := &fakeSearcher{page: s.page()}
				cs, _ := connect(t, f, fixedNow)
				if !refusedCall(t, cs, s.tool, s.args(args)) {
					t.Errorf("%v is accepted", args)
				}
				if asked := f.startsOf(); len(asked) != 0 {
					t.Errorf("the searcher was asked %v, want nothing", asked)
				}
			})
		}
	}
}

// refusedUnasked checks that a call of s with extra that names no system is
// refused in the words want, and that neither the player's system nor the
// searcher is asked for anything.
func refusedUnasked(t *testing.T, s answerSearch, extra map[string]any, want string) {
	t.Helper()
	args := s.args(extra)
	delete(args, "reference_system")
	refusedBeforeAsking(t, s.tool, args, want)
}

// refusedBeforeAsking checks that a call of tool with args, which name no
// system, is refused in the words want, and that neither the player's system nor
// the searcher is asked for anything.
func refusedBeforeAsking(t *testing.T, tool string, args map[string]any, want string) {
	t.Helper()
	f, player := answering(playerHome), atHome()
	cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
	if got := errorResultText(t, callTool(t, cs, tool, args)); got != want {
		t.Errorf("refusal = %q\nwant      %q", got, want)
	}
	if n, asked := player.callCount(), f.startsOf(); n != 0 || len(asked) != 0 {
		t.Errorf("the player's system was asked for %d times and the searcher asked %v, want neither", n, asked)
	}
}

// TestStationNoSortValueHint checks that the hint says that nothing found has a
// value for the order, with the name of an order that takes one, when search
// says so of the page, after what it says of the carriers left out, and only
// then.
func TestStationNoSortValueHint(t *testing.T) {
	sentence := func(order string) string {
		return "Spansh has no value for " + order + " for any station it found for this search, so the rows are in no order of it."
	}
	for _, s := range answerSearches() {
		hintOf := func(t *testing.T, change func(*search.StationPage), args map[string]any) any {
			t.Helper()
			p := s.page()
			p.Total, p.Page, p.Limit = len(p.Stations), 0, search.DefaultLimit
			change(&p)
			_, got := s.answer(t, p, args)
			return got["hint"]
		}
		none := func(p *search.StationPage) { p.NoSortValueFound = true }
		byVisits := ordered(search.StationSortVisits6h, search.SortDescending)
		t.Run(s.name+"/names_the_order", func(t *testing.T) {
			if got, want := hintOf(t, none, byVisits), sentence("visits_6h"); got != want {
				t.Errorf("hint = %v\nwant   %v", got, want)
			}
		})
		t.Run(s.name+"/names_the_economy", func(t *testing.T) {
			got := hintOf(t, none, map[string]any{"sort_by": "economy_share", "sort_direction": "descending", "sort_name": " Refinery "})
			if want := sentence("economy_share of Refinery"); got != want {
				t.Errorf("hint = %v\nwant   %v", got, want)
			}
		})
		t.Run(s.name+"/with_carrier_docking_access", func(t *testing.T) {
			args := map[string]any{"include_fleet_carriers": true, "carrier_docking_access": []string{"all"}}
			maps.Copy(args, byVisits)
			got := hintOf(t, func(p *search.StationPage) {
				none(p)
				p.CarrierScan = &search.AbsentScan{Scanned: len(p.Stations) + 1, Dropped: 1}
				p.Total++
			}, args)
			if want := carrierScanText(len(s.page().Stations)+1, 1, false) + " " + sentence("visits_6h"); got != want {
				t.Errorf("hint = %v\nwant   %v", got, want)
			}
		})
		t.Run(s.name+"/not_said_by_search", func(t *testing.T) {
			// The rows have no value, and search does not say that nothing
			// found has one, as when a carrier left out had it.
			if got := hintOf(t, func(*search.StationPage) {}, byVisits); got != nil {
				t.Errorf("hint = %v, want none", got)
			}
		})
	}
}

// TestVisitsOnRows checks that a row of each search shows the figures search
// gives with it, in their order and a 0 as 0, beside a sort_value of its own,
// and that a call without limits gives no row the property.
func TestVisitsOnRows(t *testing.T) {
	for _, s := range answerSearches() {
		t.Run(s.name, func(t *testing.T) {
			t.Run("the_figures_the_limits_name", func(t *testing.T) {
				args := ordered(search.StationSortVisits24h, search.SortDescending)
				args["visits"] = []any{map[string]any{"figure": "trending_24h", "max": 5}, map[string]any{"figure": "visits_6h", "min": 0}}
				text, row := s.firstRow(t, args, func(st *search.Station) {
					st.Visits = []search.VisitCount{{Figure: search.FigureTrending24h, Value: 2.5}, {Figure: search.FigureVisits6h, Value: 0}}
					st.SortValue = search.SortNumber(31)
				})
				want := []any{map[string]any{"figure": "trending_24h", "value": 2.5}, map[string]any{"figure": "visits_6h", "value": 0.0}}
				if !reflect.DeepEqual(row["visits"], want) {
					t.Errorf("visits = %v, want %v", row["visits"], want)
				}
				if row["sort_value"] != 31.0 {
					t.Errorf("sort_value = %v, want 31", row["sort_value"])
				}
				if !strings.Contains(text, `"figure":"visits_6h","value":0}`) {
					t.Errorf("the answer does not write the 0: %s", text)
				}
			})
			t.Run("one_number_twice", func(t *testing.T) {
				args := ordered(search.StationSortTrending24h, search.SortDescending)
				args["visits"] = []any{map[string]any{"figure": "trending_24h", "min": 0}}
				fraction := 0.07 // a variable, so that the product is not worked out exactly
				_, row := s.firstRow(t, args, func(st *search.Station) {
					st.Visits = []search.VisitCount{{Figure: search.FigureTrending24h, Value: fraction * 100}}
					st.SortValue = search.SortNumber(fraction * 100)
				})
				if want := []any{map[string]any{"figure": "trending_24h", "value": 7.0}}; !reflect.DeepEqual(row["visits"], want) || row["sort_value"] != 7.0 {
					t.Errorf("visits, sort_value = %v, %v; want 7 twice", row["visits"], row["sort_value"])
				}
			})
			t.Run("none_without_limits", func(t *testing.T) {
				for _, args := range []map[string]any{nil, ordered(search.StationSortVisits6h, search.SortDescending)} {
					if _, row := s.firstRow(t, args, func(st *search.Station) { st.SortValue = search.SortNumber(68) }); row["visits"] != nil {
						t.Errorf("with %v visits = %v, want it absent", args, row["visits"])
					}
				}
			})
		})
	}
}

// TestVisitsHints checks what the hint of an empty answer suggests for limits
// with one end, and for limits that no other number widens, since a station
// with no figure meets none.
func TestVisitsHints(t *testing.T) {
	for _, c := range []struct {
		name  string
		limit map[string]any
		want  string
	}{
		{"a_least", map[string]any{"figure": "visits_6h", "min": 20}, "lower a min of visits or leave visits out"},
		{"a_most", map[string]any{"figure": "visits_6h", "max": 0}, "raise a max of visits or leave visits out"},
		{"a_least_of_0", map[string]any{"figure": "visits_6h", "min": 0}, "leave visits out"},
	} {
		t.Run(c.name, func(t *testing.T) {
			p := search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit}
			_, got := answerSearches()[0].answer(t, p, map[string]any{
				"visits": []any{c.limit}, "include_fleet_carriers": true, "include_settlements": true,
			})
			if want := "No station matched this search from Sol. To widen it: " + c.want + "."; got["hint"] != want {
				t.Errorf("hint = %v\nwant   %v", got["hint"], want)
			}
		})
	}
}

// visitsNotDocumentedText is what sort_by and the argument visits both say of
// what is not known of the visit figures.
const visitsNotDocumentedText = "Spansh does not document what it counts as a visit, how trending_24h is worked out, or how far behind the figures are."

// The texts of the order and of the visit figures of the station searches, word
// for word. Each sort_by starts with words of its own and goes on in shared
// ones.
const (
	stationSortByText = "The order of the rows. Left out, by distance: nearest first, unless sort_direction is descending. " +
		"Every order but distance needs sort_direction, and each row then gives in sort_value what it was sorted by. " +
		"Rows for which Spansh has no value stand last in both directions. Rows with the same value are nearest first. " + stationSortByRest
	marketSortByText = "The order of the rows. price: a row's price_cr, cheapest first when buying and best-paying first when selling, unless sort_direction says otherwise. " +
		"quantity: a row's quantity, the station's stock when buying and its demand when selling. " +
		"distance: nearest first, unless sort_direction is descending. " +
		"Left out, it is price for a named commodity; with rare_goods rows are nearest first, unless sort_direction is descending, and price and quantity are refused there. " +
		"Every order but price and distance needs sort_direction, and each row then gives in sort_value what it was sorted by. " +
		"Rows for which Spansh has no value stand last in both directions. " +
		"Rows with the same value are nearest first, but for rows of one price, which stand in no order of distance. " + stationSortByRest
	stationSortByRest = "Words are in the order of Spansh's own words, character by character, capitals before small letters: " +
		"so government goes by Anarchy where this server says criminal. " +
		"The body_ orders are of the body a station on a surface stands on; the system_ orders are of the station's system, and system is its name. " +
		"system_powers goes by the one of the system's Powers that comes first in that order when ascending, and by the one that comes last when descending. " +
		"real_name is a second name that Spansh has been seen to give only to some space construction sites and system colonisation ships; most stations have none. " +
		"economy_share is Spansh's own figure for the economy sort_name names, and no percentage. " +
		"carrier_name and carrier_docking_access are given for fleet carriers alone, so they need include_fleet_carriers. " +
		"The visits_ orders and trending_24h are the figures of the argument visits. " + visitsNotDocumentedText + " " +
		"updated_at is when Spansh's record was updated, not when a player was there. " +
		"A record can be dated in the future by mistake and then comes first in descending order; updated_after leaves such records out. " +
		"Keep sort_by, sort_direction and sort_name the same from page to page: a later page asked with another order skips or repeats rows."
	marketSortDirectionText = "The direction of sort_by. ascending: the lowest number, the earliest time or the first word first. " +
		"descending: the highest, the latest or the last first. " +
		"price needs none, since it is then best first: the cheapest when buying, the best-paying when selling. " +
		"With one, ascending is the cheapest first and descending the dearest first, buying or selling. " +
		"Given without sort_by, it applies to the order the search has without one."
	stationSortNameText = "The economy that sort_by economy_share goes by, by its name, for example Refinery. " +
		"That order needs it, and no other order takes it. " +
		"It is matched against Spansh's list of economies, ignoring case, spaces and punctuation; " +
		"a name the list lacks is refused, and the refusal gives the names to choose from."
	visitsArgumentText = "Limits on Spansh's figures of the visits to a station, each limit on one figure; a station must meet every limit. " +
		"Both ends are included, and 0 is a limit like any other: for a count, a max of 0 asks for stations with no visit in that time. " +
		"A station for which Spansh gives no such figure meets no limit on it, a max alone included. " +
		"Each row then gives the figures the limits name, in a visits of its own. " + visitsNotDocumentedText
	visitsFigureText = "The figure to limit, once in a call: visits_6h, visits_12h, visits_24h, visits_7d and visits_30d are Spansh's counts for that many hours or days, " +
		"visits_all_time its count for all time, and trending_24h a figure of its own that is no count."
	rowVisitsText       = "The figures the limits of the input's visits name, in their order. Present only when visits was given."
	rowVisitsFigureText = "The figure, as the input's visits names it."
	rowVisitsValueText  = "Spansh's value of the figure for the station."
)

// TestStationSortTexts holds every text of the order and of the visit figures
// word for word in each of the three tools, the words of each description on
// the order, and what no text of the three may say.
func TestStationSortTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, c := range []struct {
		tool, sortBy, sortDirection string
		says                        []string // what the description holds once
	}{
		{findStations, stationSortByText, sortDirectionText, []string{
			"or that prohibit a commodity, nearest first or in another order, such as by the visits Spansh counts, a station by its name, or the stations on a given body's surface. ",
		}},
		{findCommodityMarkets, marketSortByText, marketSortDirectionText, []string{
			"where the player can buy or sell a commodity, best price first by default: cheapest when buying, best-paying when selling. ",
			"for the stations that rare goods come from, nearest first by default: each row ",
			"intent sell, min_price_cr, sort_by price and sort_by quantity are refused. ",
			filtersSentence,
		}},
		{findShipsAndModules, stationSortByText, sortDirectionText, []string{
			"or whose outfitting sells given modules, nearest first by default, or by sort_by. ",
			filtersSentence,
		}},
	} {
		t.Run(c.tool, func(t *testing.T) {
			tool := listedToolNamed(t, cs, c.tool)
			in, out := propertyTexts(t, tool), schemaTexts(t, tool.OutputSchema)
			for _, text := range []struct{ name, got, want string }{
				{"sort_by", in["sort_by"], c.sortBy},
				{"sort_direction", in["sort_direction"], c.sortDirection},
				{"sort_name", in["sort_name"], stationSortNameText},
				{"visits", in["visits"], visitsArgumentText},
				{"visits.figure", in["visits.figure"], visitsFigureText},
				{"visits.min", in["visits.min"], "Least value of the figure. A whole number, but for trending_24h, which takes fractions. Give min, max or both."},
				{"visits.max", in["visits.max"], "Greatest value of the figure. A whole number, but for trending_24h, which takes fractions. Give min, max or both."},
				{"the row's sort_value", out["stations.sort_value"], sortValueText},
				{"the row's visits", out["stations.visits"], rowVisitsText},
				{"the row's visits.figure", out["stations.visits.figure"], rowVisitsFigureText},
				{"the row's visits.value", out["stations.visits.value"], rowVisitsValueText},
			} {
				if text.got != text.want {
					t.Errorf("the text of %s is\n%q\nwant\n%q", text.name, text.got, text.want)
				}
			}
			for _, want := range c.says {
				if strings.Count(tool.Description, want) != 1 {
					t.Errorf("the description does not hold, once, %q: %q", want, tool.Description)
				}
			}
			if n := len(tool.Description); n >= 4000 {
				t.Errorf("the description is %d bytes, want under 4000", n)
			} else {
				t.Logf("description: %d bytes", n)
			}

			for _, prop := range []string{"sort_by", "visits"} {
				if strings.Count(in[prop], visitsNotDocumentedText) != 1 {
					t.Errorf("the text of %s does not hold, once, %q", prop, visitsNotDocumentedText)
				}
			}
			all := map[string]string{"the description": tool.Description}
			for prop, text := range in {
				all["the argument "+prop] = text
			}
			for prop, text := range out {
				all["the answer's "+prop] = text
			}
			for what, text := range all {
				if strings.Contains(strings.ToLower(text), "alphabetical") {
					t.Errorf("%s says alphabetical: %q", what, text)
				}
				for sentence := range strings.SplitSeq(text, ". ") {
					if strings.Contains(sentence, "economy_share") && strings.Contains(sentence, "percent") && !strings.Contains(sentence, "no percentage") {
						t.Errorf("%s calls economy_share a percentage: %q", what, sentence)
					}
				}
				if strings.ContainsFunc(text, func(r rune) bool { return r > 127 }) {
					t.Errorf("%s is not ASCII: %q", what, text)
				}
			}
		})
	}
}
