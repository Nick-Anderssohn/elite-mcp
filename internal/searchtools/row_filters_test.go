package searchtools_test

import (
	"maps"
	"reflect"
	"slices"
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
	args map[string]any            // a nil value removes the argument
	page func() search.StationPage // nil for a search that is not of stations
	want any                       // before it is normalised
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

// leastAboveMostRefusal is the refusal of least, with value, above most, the
// other limit of its pair.
func leastAboveMostRefusal(least, value, most string) string {
	return "The argument " + least + ` has the value "` + value + `", which is above ` + most + ", so nothing can meet both. " +
		"Lower it, raise " + most + ", or leave one of the two out, and call again."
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
		says:     []string{"nearest first or in another order, such as by the visits Spansh counts, a station by its name, or the stations on a given body's surface. "},
	},
	{
		tool: findCommodityMarkets,
		last: lastStationQuery,
		queries: []rowFilterQuery{
			{"the_most_to_pay", map[string]any{"max_price_cr": 51000, "min_quantity": 10000, "sort_by": "distance"}, marketPage,
				search.StationQuery{Sort: search.SortOrder[search.StationSort]{By: search.SortDistance},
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
				"Spansh marks a rare good's home station on that station's market data, so a home station whose market does not list the good now is not found.",
			}, nil},
			rowFilterHint{"every_rare_good", map[string]any{"rare_goods": true, "commodity": " "}, []string{
				"Spansh marks a rare good's home station on that station's market data, so a home station whose market does not list the good now is not found.",
			}, []string{"commodity", "min_quantity", "price_cr"}},
			rowFilterHint{"a_named_commodity", nil, nil, []string{"rare good", "home station", "price_cr"}},
		),
		texts: map[string]string{
			"station_name": stationNameText, "allegiance": stationAllegianceText, "body_name": stationBodyText,
			"max_price_cr": "Buying: the most to pay for one unit, in credits. With rare_goods it is the most to pay for the rare good, " +
				"and a good listed at price 0 is not found by it. Refused with intent sell, where min_price_cr is the limit. No limit when absent.",
			"min_price_cr": "Selling: the least to be paid for one unit, in credits. Refused with intent buy and with rare_goods, " +
				"where max_price_cr is the limit. No limit when absent.",
		},
		says: []string{
			"With rare_goods true, the search is instead for the stations that rare goods come from, nearest first by default: " +
				"each row lists in home_rare_goods the rare goods that come from the station and meet the search, each with the price ",
			"commodity, min_quantity and max_price_cr then narrow the goods; intent sell, min_price_cr, sort_by price and sort_by quantity are refused. ",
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
	{
		tool: findBodies,
		last: func(t *testing.T, f *fakeSearcher) any { return normalised(t, f.lastBodyQuery(t)) },
		queries: []rowFilterQuery{
			{"a_body", map[string]any{"body_name": "shinrarta dezhra a 1", "body_type": "planet"}, nil,
				search.BodyQuery{BodyName: "shinrarta dezhra a 1", BodyType: search.BodyTypePlanet}},
			{"stars", map[string]any{"body_type": "star", "subtypes": []string{"G (White-Yellow) Star"}}, nil,
				search.BodyQuery{BodyType: search.BodyTypeStar, Subtypes: []string{"G (White-Yellow) Star"}}},
			{"a_blank_name", map[string]any{"body_name": "  "}, nil, search.BodyQuery{}},
			{"none", nil, nil, search.BodyQuery{}},
		},
		refusals: append([]rowFilterRefusal{
			{"body_type_not_in_the_list", map[string]any{"body_type": "moon"}, nil, ""},
			{"body_type_in_spanshs_words", map[string]any{"body_type": "Planet"}, nil, ""},
			{"body_type_a_list", map[string]any{"body_type": []string{"planet"}}, nil, ""},
			{"body_name_not_a_string", map[string]any{"body_name": 5}, nil, ""},
		}, unknownBodyRefusals...),
		hints: []rowFilterHint{
			{"a_name", map[string]any{"body_name": "Mercury"}, []string{"leave body_name out"}, []string{"body_type"}},
			// A filter that leaves stars out finds nothing beside star.
			{"a_type", map[string]any{"body_type": "star", "landable": true}, []string{"leave body_type out", "leave landable out"}, []string{"body_name"}},
			{"a_blank_name", map[string]any{"body_name": " "}, nil, []string{"body_name", "body_type"}},
		},
		texts: map[string]string{
			"body_name": "The full name of one body, a planet, a moon or a star, for example Shinrarta Dezhra A 1. " + bodyNameRead,
			"body_type": "The type of body. A moon is a planet here, as Spansh has it.",
		},
		says: []string{"A moon is a Planet. body_name finds one body by its name. "},
	},
	{
		tool: findStars,
		last: func(t *testing.T, f *fakeSearcher) any { return normalised(t, f.lastStarQuery(t)) },
		queries: []rowFilterQuery{
			{"a_star", map[string]any{"star_name": "lawd 13 b"}, nil, search.StarQuery{StarName: "lawd 13 b"}},
			{"classes", map[string]any{"spectral_class": []string{"m5", " G2 "}, "luminosity_class": []string{"Va", "V"}, "kinds": []string{"m", "g"}}, nil,
				search.StarQuery{SpectralClasses: []string{"m5", "G2"}, LuminosityClasses: []string{"Va", "V"}, Kinds: []search.StarKind{search.StarM, search.StarG}}},
			{"none", map[string]any{"star_name": " "}, nil, search.StarQuery{}},
		},
		refusals: append([]rowFilterRefusal{
			{"too_many_spectral_classes", map[string]any{"spectral_class": elevenClasses}, nil, ""},
			{"too_many_luminosity_classes", map[string]any{"luminosity_class": elevenClasses}, nil, ""},
			{"a_class_not_in_a_list", map[string]any{"spectral_class": "M5"}, nil, ""},
			{"a_blank_class", map[string]any{"luminosity_class": []string{" "}}, nil,
				`The argument luminosity_class has the value " ", which is empty, and a value is required. Give it a value and call again.`},
			{"an_unknown_class", map[string]any{"luminosity_class": []string{"Vx"}},
				refused(&search.UnknownNameError{Vocabulary: search.VocabLuminosityClass, Name: "Vx", Suggestions: []string{"V"}, Listed: []string{"V", "Va"}, ListSize: 2}),
				`No luminosity class is named "Vx". Its closest names are: "V". ` + closeMeansText +
					` Every luminosity class Spansh lists, 2 names: "V", "Va". ` + refusalEndOne},
		}, unknownStarRefusals()...),
		hints: []rowFilterHint{
			{"a_name", map[string]any{"star_name": "Mercury"},
				[]string{"leave star_name out, or, if it is the name of a planet or a moon, give it to find_bodies as body_name"}, []string{"_class"}},
			{"classes", map[string]any{"spectral_class": []string{"M5"}, "luminosity_class": []string{"Va"}}, []string{
				"allow more spectral_class values or leave spectral_class out", "allow more luminosity_class values or leave luminosity_class out",
			}, []string{"star_name"}},
			// A call with as many as it may give can give no more.
			{"every_class_it_may_give", map[string]any{"spectral_class": elevenClasses[1:]}, []string{"leave spectral_class out"}, []string{"allow more", "luminosity"}},
			{"none", map[string]any{"star_name": " "}, nil, []string{"star_name", "_class"}},
		},
		texts: map[string]string{
			"star_name": "The full name of one star, for example LAWD 13 B. " + bodyNameRead +
				" The name of a planet or a moon finds nothing here: find_bodies finds those.",
			"spectral_class": "Spectral classes, as a row's spectral_class gives them; the star must be of one of them. " +
				"M alone finds only the few stars Spansh gives no digit for: ask kinds for every star of a letter from O to M, and name each class wanted here, such as M4 and M5. " +
				"Each is matched against Spansh's spectral classes, " + classRead,
			"luminosity_class": "Luminosity classes, as a row's luminosity_class gives them; the star must be of one of them. " +
				"V does not take in Va, Vab, Vb and Vz: name each one wanted. " +
				"Each is matched against Spansh's luminosity classes, " + classRead,
		},
		says: []string{"star_name finds one star by its name, and spectral_class and luminosity_class narrow the search to a star's exact class, as a row gives it. " +
			"find_stars has no filter on rings or ring hotspots, and no row shows them: find_bodies filters on them"},
	},
	{
		tool: findSystems,
		last: func(t *testing.T, f *fakeSearcher) any { return normalised(t, f.lastSystemQuery(t)) },
		queries: []rowFilterQuery{
			{"one_faction", map[string]any{"faction_states": []string{"Boom"}, "faction_government": []string{"criminal", "corporate"},
				"faction_allegiance": []string{"independent"}, "min_faction_influence_percent": 12.5, "max_faction_influence_percent": 70}, nil,
				search.SystemQuery{FactionStates: []string{"Boom"}, FactionGovernments: []search.Government{search.GovernmentCriminal, search.GovernmentCorporate},
					FactionAllegiances:         []search.Allegiance{search.AllegianceIndependent},
					MinFactionInfluencePercent: ptr(12.5), MaxFactionInfluencePercent: ptr(70.0)}},
			{"control_figures", map[string]any{"min_power_control_percent": -5.5, "max_power_control_percent": 120, "min_power_reinforcement": 1,
				"max_power_reinforcement": 2, "min_power_undermining": 3, "max_power_undermining": 4}, nil,
				search.SystemQuery{MinPowerControlPercent: ptr(-5.5), MaxPowerControlPercent: ptr(120.0), MinPowerReinforcement: ptr(int64(1)),
					MaxPowerReinforcement: ptr(int64(2)), MinPowerUndermining: ptr(int64(3)), MaxPowerUndermining: ptr(int64(4))}},
			// A given 0 is a limit, at either end.
			{"zero_is_a_limit", map[string]any{"max_power_undermining": 0, "min_power_reinforcement": 0, "max_power_control_percent": 0, "max_faction_influence_percent": 0}, nil,
				search.SystemQuery{MaxPowerUndermining: ptr(int64(0)), MinPowerReinforcement: ptr(int64(0)), MaxPowerControlPercent: ptr(0.0), MaxFactionInfluencePercent: ptr(0.0)}},
			{"one_station", map[string]any{"station_service": "shipyard", "station_name": "abraham lincoln", "max_station_arrival_ls": 99.5, "station_large_pad_only": true}, nil,
				search.SystemQuery{StationService: search.ServiceShipyard, StationName: "abraham lincoln", MaxStationArrivalLS: 99.5, StationLargePadOnly: true}},
			{"none", map[string]any{"station_name": " "}, nil, search.SystemQuery{}},
		},
		refusals: []rowFilterRefusal{
			{"influence_least_above_most", map[string]any{"min_faction_influence_percent": 70.5, "max_faction_influence_percent": 0}, nil,
				leastAboveMostRefusal("min_faction_influence_percent", "70.5", "max_faction_influence_percent")},
			{"control_least_above_most", map[string]any{"min_power_control_percent": 0, "max_power_control_percent": -1}, nil,
				leastAboveMostRefusal("min_power_control_percent", "0", "max_power_control_percent")},
			{"reinforcement_least_above_most", map[string]any{"min_power_reinforcement": 2, "max_power_reinforcement": 1}, nil,
				leastAboveMostRefusal("min_power_reinforcement", "2", "max_power_reinforcement")},
			{"undermining_least_above_most", map[string]any{"min_power_undermining": 1, "max_power_undermining": 0}, nil,
				leastAboveMostRefusal("min_power_undermining", "1", "max_power_undermining")},
			{"influence_above_100", map[string]any{"min_faction_influence_percent": 100.1}, nil, ""},
			{"influence_below_0", map[string]any{"max_faction_influence_percent": -1}, nil, ""},
			{"control_above_the_most", map[string]any{"max_power_control_percent": search.MaxControlFigure + 1}, nil, ""},
			{"control_below_the_least", map[string]any{"min_power_control_percent": -search.MaxControlFigure - 1}, nil, ""},
			{"reinforcement_below_0", map[string]any{"min_power_reinforcement": -1}, nil, ""},
			{"undermining_in_parts", map[string]any{"max_power_undermining": 1.5}, nil, ""},
			// A security level, governments no faction has and Spansh's word.
			{"faction_government_anarchy", map[string]any{"faction_government": []string{"anarchy"}}, nil, ""},
			{"faction_government_none", map[string]any{"faction_government": []string{"none"}}, nil, ""},
			{"faction_allegiance_thargoid", map[string]any{"faction_allegiance": []string{"thargoid"}}, nil, ""},
			{"faction_allegiance_in_spanshs_words", map[string]any{"faction_allegiance": []string{"Independent"}}, nil, ""},
			{"station_arrival_0", map[string]any{"max_station_arrival_ls": 0}, nil, ""},
			{"large_pad_not_a_boolean", map[string]any{"station_large_pad_only": "yes"}, nil, ""},
			{"unknown_station", map[string]any{"station_name": "Exmple Port"},
				&search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Exmple Port", Suggestions: []string{"Example Port"}},
				`No station is named "Exmple Port". The closest names Spansh lists are: "Example Port". ` +
					"If one of them is what the user meant, call again with that name; otherwise check the name with the user."},
		},
		hints: []rowFilterHint{
			{"one_faction", map[string]any{"faction_government": []string{"corporate"}, "faction_allegiance": []string{"empire"},
				"min_faction_influence_percent": 40, "max_faction_influence_percent": 70}, []string{
				"allow more faction_government values or leave faction_government out", "allow more faction_allegiance values or leave faction_allegiance out",
				"lower min_faction_influence_percent or leave it out", "raise max_faction_influence_percent or leave it out",
			}, []string{"faction_states", "power_", "station"}},
			{"control_figures", map[string]any{"min_power_control_percent": 1, "max_power_control_percent": 2, "min_power_reinforcement": 1,
				"max_power_reinforcement": 2, "min_power_undermining": 1, "max_power_undermining": 2}, []string{
				"lower min_power_control_percent or leave it out", "raise max_power_control_percent or leave it out",
				"lower min_power_reinforcement or leave it out", "raise max_power_reinforcement or leave it out",
				"lower min_power_undermining or leave it out", "raise max_power_undermining or leave it out",
			}, []string{"faction", "station"}},
			// A limit at the end of its range cannot be moved, and a list of
			// every value takes no more; leaving either out still widens.
			{"at_the_end", map[string]any{"min_faction_influence_percent": 0, "max_faction_influence_percent": 100, "min_power_undermining": 0,
				"faction_allegiance": strs(search.AllFactionAllegiances())}, []string{
				"leave min_faction_influence_percent out", "leave max_faction_influence_percent out", "leave min_power_undermining out", "leave faction_allegiance out",
			}, []string{"lower", "raise", "allow more"}},
			{"one_station", map[string]any{"station_name": "Example Port", "max_station_arrival_ls": 100, "station_large_pad_only": true}, []string{
				"leave station_name out", "raise max_station_arrival_ls or leave it out", "set station_large_pad_only to false, if a smaller ship will do",
			}, []string{"station_service", "faction"}},
			{"none", map[string]any{"station_name": " ", "station_large_pad_only": false, "faction_government": []string{}}, nil, []string{"station", "faction", "power_"}},
		},
		texts: map[string]string{
			"faction_states": "States of a minor faction, any of these. Each is matched against Spansh's faction states, ignoring case, spaces and punctuation, " +
				"for example Boom or Civil War. " + oneFactionText + " None is a state too: asking for it finds systems with a faction in no state.",
			"faction_government": "Governments of a minor faction, any of these. Each is Spansh's name for the government in lower case with _ for a space, but criminal, " +
				"which Spansh and the game's symbol still call Anarchy and the game has shown as Criminal since its update 4.5.0.0. " + oneFactionText +
				" A row's factions show Spansh's own word, such as Anarchy.",
			"faction_allegiance":            "Allegiances of a minor faction, any of these; independent finds the factions Spansh calls Independent. " + oneFactionText,
			"min_faction_influence_percent": "Least influence of a minor faction in the system, in percent. " + oneFactionText + " No limit when absent.",
			"max_faction_influence_percent": "Greatest influence of a minor faction in the system, in percent. " + oneFactionText + " No limit when absent.",
			"min_power_control_percent": "Least control progress of the system, in percent, the figure a row gives as power_control_percent. " +
				"The figure can be below 0 and above 100. " + noFigureText,
			"max_power_control_percent": "Greatest control progress of the system, in percent, the figure a row gives as power_control_percent. " +
				"The figure can be below 0 and above 100. " + noFigureText,
			"min_power_reinforcement": "Least reinforcement figure of the system, the one a row gives as power_reinforcement. " + noFigureText,
			"max_power_reinforcement": "Greatest reinforcement figure of the system, the one a row gives as power_reinforcement; 0 is a limit too. " + noFigureText,
			"min_power_undermining":   "Least undermining figure of the system, the one a row gives as power_undermining. " + noFigureText,
			"max_power_undermining":   "Greatest undermining figure of the system, the one a row gives as power_undermining; 0 is a limit too. " + noFigureText,
			"station_service": "A service one of the system's stations must offer. " + oneStationText +
				" Each row then gives matching_station, the nearest such station to the arrival star, and matching_stations, how many there are; " +
				"find_stations with reference_system_only lists them all.",
			"station_name": "The name of one of the system's stations, for example Abraham Lincoln. Matched against Spansh's station names ignoring case; " +
				"when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back. " + oneStationRowText,
			"max_station_arrival_ls": "Greatest distance of one of the system's stations from the arrival star, in light seconds. " + oneStationRowText + " No limit when absent.",
			"station_large_pad_only": "Only systems with a station that has a large landing pad. " +
				"The search asks by the number of large pads, which Spansh does not give for some stations, such as some megaships, so a system whose only such station is one of them can be missing. " + oneStationRowText,
		},
		// The other changed sentences are findSystemsFactionSentences.
		says: []string{"systems with a given station, or one that offers a given service, and systems with at least a given population. "},
	},
}

// elevenClasses are one class more than a call may give.
var elevenClasses = []string{"M", "M0", "M1", "M2", "M3", "M4", "M5", "M6", "M7", "M8", "M9"}

// ptr returns a pointer to v, for a limit whose 0 is one.
func ptr[T any](v T) *T { return &v }

// The runs of words the texts of find_systems share: which faction must meet
// the filters on one, which station those on one, and which systems the
// control figures leave out. A struct tag takes no constant, so the texts are
// held to these copies.
const (
	oneFactionText = "One and the same faction must meet faction_states, faction_government, faction_allegiance and the influence limits, as far as they are given: " +
		"with factions_present one of those it names, else with controlling_faction that one, else any faction of the system."
	oneStationText = "One and the same station must meet station_service, station_name, max_station_arrival_ls and station_large_pad_only, as far as they are given. " +
		"Fleet carriers and on-foot settlements do not count, nor does a station whose type Spansh does not give."
	oneStationRowText = oneStationText + " Each row then gives matching_station and matching_stations, as station_service says."
	noFigureText      = "A system no Power controls has no such figure and is never found by this. No limit when absent."
	bodyNameRead      = "Matched against Spansh's body names ignoring case; an unknown name gets the closest names back."
	classRead         = "ignoring case, spaces and punctuation; a name the list lacks is refused with names to choose from."
)

// unknownStarRefusals are unknownBodyRefusals for star_name.
func unknownStarRefusals() []rowFilterRefusal {
	out := slices.Clone(unknownBodyRefusals)
	for i := range out {
		out[i].args = map[string]any{"star_name": out[i].args["body_name"]}
	}
	return out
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
	case search.BodyQuery:
		q.ReferenceSystem = "Sol"
		return normalised(t, q)
	case search.StarQuery:
		q.ReferenceSystem = "Sol"
		return normalised(t, q)
	case search.SystemQuery:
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
					if c.page != nil {
						f.page = c.page()
					}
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

// TestSystemFiguresKeepTheirSideOfALimit checks that a row of find_systems never
// shows a figure on the other side of a limit the call gave: an influence, of
// the faction that meets the limit and of another the row lists, a control
// progress, and the matching station's distance.
func TestSystemFiguresKeepTheirSideOfALimit(t *testing.T) {
	answer := func(t *testing.T, influence, control, arrival float64, args map[string]any) map[string]any {
		t.Helper()
		p := emptySystemPage()
		p.Total = 1
		p.Systems = []search.SystemInfo{{
			Name: "Test System", UpdatedAt: fixedNow, ControllingPower: "Made Up Power", PowerControlProgress: control,
			Factions:        []search.FactionPresence{{Name: "Test Faction", State: "None", Influence: influence}},
			MatchingStation: &search.SystemStation{Name: "Example Terminal", ArrivalLS: arrival, LargestPad: search.PadLarge}, MatchingStations: 1,
		}}
		cs, _ := connect(t, &fakeSearcher{systemPage: p}, fixedNow)
		_, got := mcptest.Answer(t, callTool(t, cs, findSystems, overArgs(findSystems, args)))
		return got["systems"].([]any)[0].(map[string]any)
	}
	for _, c := range []struct {
		name        string
		fraction    float64
		least, most any
		want        float64
	}{
		{"no_limit", 0.6996, nil, nil, 70},
		{"below_the_least", 0.6996, 70, nil, 69.96},
		{"just_below_the_least", 0.69998, 70, nil, 69.998},
		{"meets_the_least", 0.7, 70, nil, 70},
		{"meets_an_odd_least", 0.6996, 69.96, nil, 70},
		{"meets_an_odd_most", 0.6996, nil, 69.96, 69.96},
		{"above_the_most", 0.70004, nil, 70, 70.004},
		{"between", 0.45551, 45.55, 45.56, 45.55},
		// 0.57 times 100 is a little under 57, and is 57.
		{"noise_at_the_least", 0.57, 57, nil, 57},
		{"noise_at_the_most", 0.14, nil, 14, 14},
	} {
		t.Run(c.name, func(t *testing.T) {
			row := answer(t, c.fraction, c.fraction, 1, map[string]any{
				"factions_present":              []string{"Test Faction"},
				"min_faction_influence_percent": c.least, "max_faction_influence_percent": c.most,
				"min_power_control_percent": c.least, "max_power_control_percent": c.most,
			})
			if got := row["factions"].([]any)[0].(map[string]any)["influence_percent"]; got != c.want {
				t.Errorf("influence_percent = %v, want %v", got, c.want)
			}
			if got := row["power_control_percent"]; got != c.want {
				t.Errorf("power_control_percent = %v, want %v", got, c.want)
			}
		})
	}
	t.Run("below_0", func(t *testing.T) {
		row := answer(t, 0.5, -0.00049, 1, map[string]any{"max_power_control_percent": -0.01})
		if got := row["power_control_percent"]; got != -0.05 {
			t.Errorf("power_control_percent = %v, want -0.05", got)
		}
	})
	t.Run("matching_station", func(t *testing.T) {
		for _, c := range []struct{ arrival, most, want float64 }{
			{99.6, 100, 100}, {99.6, 99.7, 99}, {0.4, 0.5, 0}, {6.5, 1000, 7},
		} {
			row := answer(t, 0.5, 0.5, c.arrival, map[string]any{"max_station_arrival_ls": c.most})
			if got := row["matching_station"].(map[string]any)["arrival_ls"]; got != c.want {
				t.Errorf("a station %v ls away within %v is shown at %v, want %v", c.arrival, c.most, got, c.want)
			}
		}
	})
}
