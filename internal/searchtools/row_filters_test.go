package searchtools_test

import (
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of the arguments that filter on what a row of a
// search shows: the query each makes, what is refused, the hint of an empty
// answer, and the texts. updated_after has tests of its own
// (TestUpdatedAfterInEveryTool), and what the three station searches share is
// also held by TestSharedStationFilters.

// rowFilterSearch is one search with such arguments.
type rowFilterSearch struct {
	tool string
	// last returns the one query the searcher was given, as the domain
	// normalises it.
	last     func(*testing.T, *fakeSearcher) any
	queries  []rowFilterQuery
	refusals []rowFilterRefusal
	hints    []rowFilterHint
	// texts are the schema texts of the arguments, by their path as
	// propertyTexts gives it, and says what the description holds once.
	texts map[string]string
	says  []string
}

// rowFilterQuery is a call from Sol, over noSystemArgs, and its query.
type rowFilterQuery struct {
	name string
	args map[string]any // a nil value removes the argument
	page func() search.StationPage
	want any // before it is normalised
}

// rowFilterRefusal is a call that is refused: by the tool's schema when want
// is empty, by the tool or the domain when err is nil, before any search is
// asked, and else by the search, with err.
type rowFilterRefusal struct {
	name string
	args map[string]any
	err  error
	want string
}

// rowFilterHint is a call that finds nothing, and what its hint says once and
// what it does not say.
type rowFilterHint struct {
	name      string
	args      map[string]any
	want, not []string
}

// wrongPriceRefusal is the refusal of a price limit of the intent not asked
// for: arg with value, where right is the one to give.
func wrongPriceRefusal(arg, value, right string) string {
	return "The argument " + arg + ` has the value "` + value + `", which is a limit of the other intent: ` +
		"buying takes max_price_cr, the most to pay, and selling min_price_cr, the least to be paid. " +
		"Give " + right + " instead, or correct intent, and call again."
}

// shipPriceRefusal is the refusal of max_ship_price_cr without ships.
func shipPriceRefusal(value string) string {
	return `The argument max_ship_price_cr has the value "` + value + `", which narrows ships, and the call gives no ships. ` +
		"Give ships too, or leave this argument out, and call again."
}

// independentRefusal is the refusal of independent beside another allegiance.
const independentRefusal = `The argument allegiance has the value "independent", which is given together with another allegiance, ` +
	"and Spansh cannot look for both at once. Search twice, once with independent alone and once with the others."

// unknownBodyRefusals are the refusals of a body's name the lookup does not
// offer, which are one in every tool that takes a body's name.
var unknownBodyRefusals = []rowFilterRefusal{
	{"unknown_body", map[string]any{"body_name": "Mercurry"},
		&search.UnknownNameError{Vocabulary: search.VocabBody, Name: "Mercurry", Suggestions: []string{"Mercury", "Example 1"}},
		`No body is named "Mercurry". The closest names Spansh lists are: "Mercury", "Example 1". ` +
			"Spansh holds only bodies that players have scanned. " +
			"If one of them is what the user meant, call again with that name; otherwise check the name with the user."},
	{"unknown_body_with_none_close", map[string]any{"body_name": "Qwxzzy"},
		&search.UnknownNameError{Vocabulary: search.VocabBody, Name: "Qwxzzy"},
		`No body is named "Qwxzzy", and Spansh lists no similar names. ` +
			"Spansh holds only bodies that players have scanned. Check the name with the user and call again."},
}

// stationRefusals are the refusals of the shared station filters, one in the
// three station searches, with a tool's own added.
func stationRefusals(own ...rowFilterRefusal) []rowFilterRefusal {
	shared := append([]rowFilterRefusal{
		{"independent_with_another", map[string]any{"allegiance": []string{"empire", "independent"}}, nil, independentRefusal},
		{"allegiance_not_in_the_list", map[string]any{"allegiance": []string{"Independent"}}, nil, ""},
		{"allegiance_not_a_list", map[string]any{"allegiance": "empire"}, nil, ""},
		{"body_name_not_a_string", map[string]any{"body_name": 5}, nil, ""},
		{"unknown_station", map[string]any{"station_name": "Exmple Port"},
			&search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Exmple Port", Suggestions: []string{"Example Port"}},
			`No station is named "Exmple Port". The closest names Spansh lists are: "Example Port". ` +
				"If one of them is what the user meant, call again with that name; otherwise check the name with the user."},
	}, unknownBodyRefusals...)
	return append(shared, own...)
}

// stationHints are the hints of the shared station filters, with a tool's own
// added.
func stationHints(own ...rowFilterHint) []rowFilterHint {
	const more, out = "allow more allegiance values or leave allegiance out", "leave allegiance out"
	shared := []rowFilterHint{
		{"one_allegiance", map[string]any{"allegiance": []string{"empire"}}, []string{more}, nil},
		// independent is given alone, and beside the five others nothing is
		// left to add: leaving allegiance out is all that widens.
		{"independent", map[string]any{"allegiance": []string{"independent"}}, []string{out}, []string{"allow more allegiance"}},
		{"every_other_allegiance", map[string]any{"allegiance": []string{"alliance", "empire", "federation", "pilots_federation", "thargoid", "empire"}},
			[]string{out}, []string{"allow more allegiance"}},
		{"names", map[string]any{"station_name": "Example Port", "body_name": "Mercury"},
			[]string{"leave station_name out", "leave body_name out"}, []string{"allegiance"}},
	}
	return append(shared, own...)
}

// lastStationQuery is last of the three station searches.
func lastStationQuery(t *testing.T, f *fakeSearcher) any { return normalised(t, f.lastQuery(t)) }

// rowFilterSearches are the searches with arguments that filter on what a row
// shows.
var rowFilterSearches = []rowFilterSearch{
	{
		tool: findStations,
		last: lastStationQuery,
		queries: []rowFilterQuery{
			{"a_station_on_a_body", map[string]any{"station_name": "example port", "body_name": "mercury", "allegiance": []string{"alliance", "empire"}}, solPage,
				search.StationQuery{StationName: "example port", BodyName: "mercury", Allegiances: []search.Allegiance{search.AllegianceAlliance, search.AllegianceEmpire}}},
			{"independent", map[string]any{"allegiance": []string{"independent"}}, solPage,
				search.StationQuery{Allegiances: []search.Allegiance{search.AllegianceIndependent}}},
			{"none", nil, solPage, search.StationQuery{}},
		},
		refusals: stationRefusals(),
		hints:    stationHints(),
		texts:    map[string]string{"station_name": stationNameText, "allegiance": stationAllegianceText, "body_name": stationBodyText},
		says:     []string{"nearest first, a station by its name, or the stations on a given body's surface. "},
	},
	{
		tool: findCommodityMarkets,
		last: lastStationQuery,
		queries: []rowFilterQuery{
			{"the_most_to_pay", map[string]any{"max_price_cr": 51000, "min_quantity": 10000, "sort_by": "distance"}, marketPage,
				search.StationQuery{Sort: search.SortDistance,
					Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 10000, MaxPrice: intPtr(51000)}}},
			{"the_least_to_be_paid", map[string]any{"intent": "sell", "min_price_cr": 1}, marketPage,
				search.StationQuery{Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideSell, MinPrice: intPtr(1)}}},
			{"at_a_named_station", map[string]any{"station_name": "example port", "body_name": "mercury", "allegiance": []string{"independent"}}, marketPage,
				search.StationQuery{StationName: "example port", BodyName: "mercury", Allegiances: []search.Allegiance{search.AllegianceIndependent},
					Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy}}},
			{"one_rare_good", map[string]any{"rare_goods": true, "commodity": "example tea", "min_quantity": 3, "max_price_cr": 4000}, namedRareGoodPage,
				search.StationQuery{HomeRareGoods: true, RareGood: &search.RareGoodFilter{Commodity: "example tea", MinQuantity: 3, MaxPrice: intPtr(4000)}}},
			// A rare good's supply has no default, and a call that narrows
			// nothing makes the query it made before.
			{"one_rare_good_by_name", map[string]any{"rare_goods": true, "commodity": "example tea", "intent": "buy"}, namedRareGoodPage,
				search.StationQuery{HomeRareGoods: true, RareGood: &search.RareGoodFilter{Commodity: "example tea"}}},
			{"every_rare_good", map[string]any{"rare_goods": true, "commodity": nil, "intent": nil}, rareGoodsPage, search.StationQuery{HomeRareGoods: true}},
			{"none", nil, marketPage, search.StationQuery{Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy}}},
		},
		refusals: stationRefusals(
			rowFilterRefusal{"the_most_to_pay_when_selling", map[string]any{"intent": "sell", "max_price_cr": 50000}, nil,
				wrongPriceRefusal("max_price_cr", "50000", "min_price_cr")},
			rowFilterRefusal{"the_least_to_be_paid_when_buying", map[string]any{"min_price_cr": 50000}, nil,
				wrongPriceRefusal("min_price_cr", "50000", "max_price_cr")},
			rowFilterRefusal{"both_limits", map[string]any{"max_price_cr": 60000, "min_price_cr": 50000}, nil,
				wrongPriceRefusal("min_price_cr", "50000", "max_price_cr")},
			rowFilterRefusal{"the_least_to_be_paid_for_a_rare_good", map[string]any{"rare_goods": true, "min_price_cr": 5}, nil,
				"With rare_goods true the search is for the stations that rare goods come from, and these arguments do not apply to it: min_price_cr. " +
					"Leave them out and call again; to buy or sell one rare good, name it in commodity and leave rare_goods out."},
			rowFilterRefusal{"a_price_of_0", map[string]any{"max_price_cr": 0}, nil, ""},
			rowFilterRefusal{"a_price_above_the_most", map[string]any{"max_price_cr": search.MaxPriceCR + 1}, nil, ""},
			rowFilterRefusal{"half_a_credit", map[string]any{"intent": "sell", "min_price_cr": 1.5}, nil, ""},
		),
		hints: stationHints(
			rowFilterHint{"the_most_to_pay", map[string]any{"max_price_cr": 50000}, []string{"raise max_price_cr or leave it out"}, []string{"min_price_cr", "min_quantity"}},
			rowFilterHint{"the_least_to_be_paid", map[string]any{"intent": "sell", "min_price_cr": 50000}, []string{"lower min_price_cr or leave it out"}, []string{"max_price_cr"}},
			rowFilterHint{"one_rare_good", map[string]any{"rare_goods": true, "commodity": "Tritium", "min_quantity": 1, "max_price_cr": 4000}, []string{
				"leave commodity out, as it may be no rare good: a search for it without rare_goods, with intent buy, finds where it is sold",
				"lower min_quantity or leave it out", "raise max_price_cr or leave it out",
			}, nil},
			rowFilterHint{"every_rare_good", map[string]any{"rare_goods": true, "commodity": " "}, nil, []string{"commodity", "min_quantity", "price_cr"}},
			rowFilterHint{"a_named_commodity", nil, nil, []string{"rare good", "price_cr"}},
		),
		texts: map[string]string{
			"station_name": stationNameText, "allegiance": stationAllegianceText, "body_name": stationBodyText,
			"max_price_cr": "Buying: the most to pay for one unit, in credits. With rare_goods it is the most to pay for the rare good, " +
				"and a good listed at price 0 is not found by it. Refused with intent sell, where min_price_cr is the limit. No limit when absent.",
			"min_price_cr": "Selling: the least to be paid for one unit, in credits. Refused with intent buy and with rare_goods, " +
				"where max_price_cr is the limit. No limit when absent.",
		},
		says: []string{
			"With rare_goods true, the search is instead for the stations that rare goods come from, nearest first: " +
				"each row lists in home_rare_goods the rare goods that come from the station and meet the search, each with the price ",
			"commodity, min_quantity and max_price_cr then narrow the goods; intent sell, min_price_cr and sort_by price are refused. ",
			"Left out, max_age_days is 3, and 30 with rare_goods. ",
		},
	},
	{
		tool: findShipsAndModules,
		last: lastStationQuery,
		queries: []rowFilterQuery{
			{"a_ship_price", map[string]any{"ships": []string{"Python", "Anaconda"}, "max_ship_price_cr": 50000000}, shipPage,
				search.StationQuery{Ships: []string{"Python", "Anaconda"}, MaxShipPrice: intPtr(50000000)}},
			{"a_module_price", map[string]any{"ships": nil, "modules": []any{
				map[string]any{"name": "Fuel Scoop", "class": 5, "rating": "A", "max_price_cr": 9000000}, map[string]any{"name": "Pulse Laser"},
			}}, modulePage, search.StationQuery{Modules: []search.ModuleFilter{
				{Name: "Fuel Scoop", Class: intPtr(5), Rating: search.RatingA, MaxPrice: intPtr(9000000)}, {Name: "Pulse Laser"},
			}}},
			{"at_a_named_station", map[string]any{"station_name": "example port", "body_name": "mercury", "allegiance": []string{"independent"}}, shipPage,
				search.StationQuery{StationName: "example port", BodyName: "mercury", Allegiances: []search.Allegiance{search.AllegianceIndependent},
					Ships: []string{"Anaconda"}}},
			{"none", nil, shipPage, search.StationQuery{Ships: []string{"Anaconda"}}},
		},
		refusals: stationRefusals(
			rowFilterRefusal{"a_ship_price_without_ships", map[string]any{
				"ships": nil, "modules": []any{map[string]any{"name": "Fuel Scoop"}}, "max_ship_price_cr": 50000000,
			}, nil, shipPriceRefusal("50000000")},
			rowFilterRefusal{"a_ship_price_of_0", map[string]any{"max_ship_price_cr": 0}, nil, ""},
			rowFilterRefusal{"a_module_price_of_0", map[string]any{"modules": []any{map[string]any{"name": "Fuel Scoop", "max_price_cr": 0}}}, nil, ""},
			rowFilterRefusal{"a_module_price_above_the_most", map[string]any{
				"modules": []any{map[string]any{"name": "Fuel Scoop", "max_price_cr": search.MaxPriceCR + 1}},
			}, nil, ""},
			// The domain's own rules name each argument as a call gives it.
			rowFilterRefusal{"a_module_price_of_the_domain", nil,
				&search.InvalidQueryError{Field: "Modules.MaxPrice", Problem: search.ProblemBelowMin, Value: "0"},
				`The argument modules.max_price_cr has the value "0", which is below the least value allowed. ` +
					"Use a value no lower than the minimum the tool's input schema gives, or leave it out."},
		),
		hints: stationHints(
			rowFilterHint{"a_ship_price", map[string]any{"max_ship_price_cr": 50000000}, []string{"raise max_ship_price_cr or leave it out"}, []string{"module's"}},
			rowFilterHint{"a_module_price", map[string]any{"ships": nil, "modules": []any{map[string]any{"name": "Fuel Scoop", "max_price_cr": 5}}},
				[]string{"raise a module's max_price_cr or leave it out"}, []string{"max_ship_price_cr", "class or rating"}},
			rowFilterHint{"no_price", nil, nil, []string{"price"}},
		),
		texts: map[string]string{
			"station_name": stationNameText, "allegiance": stationAllegianceText, "body_name": stationBodyText,
			"max_ship_price_cr": "The most to pay for a ship, in credits: one limit, which the station's offer for each ship in ships must meet. " +
				"An offer for which Spansh gives no price does not meet it. Refused without ships. No limit when absent.",
			"modules.max_price_cr": "The most to pay for the module, in credits. The offer that meets it must have the name, the class and the rating asked for too. " +
				"An offer for which Spansh gives no price does not meet it. No limit when absent.",
		},
		says: []string{
			"are optional, as is a price limit; when given, one offer must match the name, the class, the rating and the price together. ",
			"a price Spansh does not give is left out, and an offer without one meets no price limit. ",
		},
	},
}

// namedRareGoodPage is a page of a rare goods search that names Example Tea.
func namedRareGoodPage() search.StationPage {
	p := rareGoodsPage()
	p.RareGood = &search.RareGoodFilter{Commodity: "Example Tea"}
	p.Stations, p.Total = p.Stations[1:], 1
	return p
}

// overArgs returns the arguments of a call to tool from Sol with extra added;
// a nil value of extra removes the argument.
func overArgs(tool string, extra map[string]any) map[string]any {
	args := namedArgs(tool, "Sol")
	maps.Copy(args, extra)
	maps.DeleteFunc(args, func(_ string, v any) bool { return v == nil })
	return args
}

// fromSol returns q with Sol as its starting system, normalised.
func fromSol(t *testing.T, q any) any {
	t.Helper()
	switch q := q.(type) {
	case search.StationQuery:
		q.ReferenceSystem = "Sol"
		return normalised(t, q)
	}
	t.Fatalf("the test knows no query of the type %T", q)
	return nil
}

// TestRowFilters checks, for each search with arguments that filter on what a
// row shows, the queries they make, that a wrong call is refused in words that
// name its arguments and that the search is then not asked, and what the hint
// of an empty answer says.
func TestRowFilters(t *testing.T) {
	for _, s := range rowFilterSearches {
		t.Run(s.tool+"/query", func(t *testing.T) {
			for _, c := range s.queries {
				t.Run(c.name, func(t *testing.T) {
					f := answering("Sol")
					f.page = c.page()
					cs, _ := connect(t, f, fixedNow)
					mcptest.Answer(t, callTool(t, cs, s.tool, overArgs(s.tool, c.args)))
					if got, want := s.last(t, f), fromSol(t, c.want); !reflect.DeepEqual(got, want) {
						t.Errorf("query = %+v\nwant    %+v", got, want)
					}
				})
			}
		})
		t.Run(s.tool+"/refusals", func(t *testing.T) {
			for _, c := range s.refusals {
				t.Run(c.name, func(t *testing.T) {
					f := answering("Sol")
					f.err = c.err
					cs, _ := connect(t, f, fixedNow)
					args := overArgs(s.tool, c.args)
					if c.want == "" {
						if !refusedCall(t, cs, s.tool, args) {
							t.Errorf("a call with %v is accepted", c.args)
						}
					} else if got := errorResultText(t, callTool(t, cs, s.tool, args)); got != c.want {
						t.Errorf("refusal = %q\nwant      %q", got, c.want)
					}
					if asked := f.startsOf(); c.err == nil && len(asked) != 0 {
						t.Errorf("the searcher was asked %v, want nothing", asked)
					}
				})
			}
		})
		t.Run(s.tool+"/hints", func(t *testing.T) {
			for _, c := range s.hints {
				t.Run(c.name, func(t *testing.T) {
					// answering's pages hold no row.
					f := answering("Sol")
					if c.args["rare_goods"] == true {
						f.page.Market, f.page.RareGood = nil, &search.RareGoodFilter{Commodity: "Tritium"}
					}
					cs, _ := connect(t, f, fixedNow)
					_, got := mcptest.Answer(t, callTool(t, cs, s.tool, overArgs(s.tool, c.args)))
					hint, _ := got["hint"].(string)
					if hint == "" {
						t.Fatal("an empty answer has no hint")
					}
					for _, want := range c.want {
						if strings.Count(hint, want) != 1 {
							t.Errorf("hint %q does not say %q once", hint, want)
						}
					}
					for _, not := range c.not {
						if strings.Contains(hint, not) {
							t.Errorf("hint %q says %q", hint, not)
						}
					}
				})
			}
		})
	}
}

// TestRowFilterTexts checks, word for word, the texts of the arguments that
// filter on what a row shows, and what each description says of them.
func TestRowFilterTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, s := range rowFilterSearches {
		t.Run(s.tool, func(t *testing.T) {
			tool := listedToolNamed(t, cs, s.tool)
			texts := propertyTexts(t, tool)
			for prop, want := range s.texts {
				if texts[prop] != want {
					t.Errorf("the text of %s is\n%q\nwant\n%q", prop, texts[prop], want)
				}
			}
			for _, want := range s.says {
				if strings.Count(tool.Description, want) != 1 {
					t.Errorf("the description does not hold, once, %q: %q", want, tool.Description)
				}
			}
			if n := len(tool.Description); n >= 4000 {
				t.Errorf("the description is %d bytes, want under 4000", n)
			} else {
				t.Logf("description: %d bytes", n)
			}
			for what, text := range texts {
				if strings.ContainsFunc(text, func(r rune) bool { return r > 127 }) {
					t.Errorf("the text of %s is not ASCII: %q", what, text)
				}
			}
		})
	}
}
