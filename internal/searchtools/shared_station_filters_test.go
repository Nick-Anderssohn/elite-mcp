package searchtools_test

import (
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file holds the tests of the station filters that find_stations,
// find_commodity_markets and find_ships_and_modules share: that each works
// alike in the three tools, and that each text is one text, true in the three.

// stationSearch is one of the three tools that take the shared filters, with
// a call it accepts and a page that answers it.
type stationSearch struct {
	tool string
	args func(extra map[string]any) map[string]any
	page func() search.StationPage
}

var stationSearches = []stationSearch{
	{findStations, func(extra map[string]any) map[string]any {
		args := namedArgs(findStations, "Sol")
		maps.Copy(args, extra)
		return args
	}, solPage},
	{findCommodityMarkets, marketArgs, marketPage},
	{findShipsAndModules, shipArgs, shipPage},
}

// answerSearch is one of the four searches whose rows the tests below look at:
// the three tools, and find_commodity_markets with rare_goods, whose rows are
// built apart.
type answerSearch struct {
	name, tool string
	args       func(extra map[string]any) map[string]any
	page       func() search.StationPage
}

// answerSearches are the four of them.
func answerSearches() []answerSearch {
	var out []answerSearch
	for _, s := range stationSearches {
		out = append(out, answerSearch{s.tool, s.tool, s.args, s.page})
	}
	return append(out, answerSearch{"rare_goods", findCommodityMarkets, rareGoodsArgs, rareGoodsPage})
}

// firstRow calls s with extra on a searcher that answers with s's page after
// change, and returns the answer as text and its first row.
func (s answerSearch) firstRow(t *testing.T, extra map[string]any, change func(*search.Station)) (string, map[string]any) {
	t.Helper()
	p := s.page()
	p.Stations = slices.Clone(p.Stations[:1])
	change(&p.Stations[0])
	text, got := s.answer(t, p, extra)
	return text, got["stations"].([]any)[0].(map[string]any)
}

// answer calls s with extra on a searcher that answers p, and returns the
// answer as text and decoded.
func (s answerSearch) answer(t *testing.T, p search.StationPage, extra map[string]any) (string, map[string]any) {
	t.Helper()
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	return mcptest.Answer(t, callTool(t, cs, s.tool, s.args(extra)))
}

// sharedFilter is one of the shared filters: what a call gives, what it makes
// of the query, the closed list of its values, the query field a refusal and a
// warning name it by, its hint, and its schema text.
type sharedFilter struct {
	name  string
	value any // as a call gives it
	field string
	set   func(*search.StationQuery) // what value sets in the query
	enum  []any                      // nil for a free string
	// enumOf is the property of an item that holds the closed list, for a
	// filter whose items are objects; "" for a list of plain values.
	enumOf string
	// notInList is a value the closed list lacks, which the schema refuses.
	notInList string
	// hint is what the hint of an empty answer suggests for the filter; "" for
	// one that no hint ever names, since it cannot empty an answer Spansh gave
	// no row for.
	hint string
	// idle is a value that narrows nothing, for which no hint is given.
	idle any
	text string
	// needs are the other arguments a call with the filter must give, nil for
	// none, and setNeeds what they set in the query.
	needs    map[string]any
	setNeeds func(*search.StationQuery)
	// inRows says that a row of every one of the three tools has a property of
	// the filter's name, at least of a call that gives the filter.
	inRows bool
}

// argument is how a refusal names the filter: by the property of an item that
// holds the closed list, where there is one.
func (f sharedFilter) argument() string {
	if f.enumOf != "" {
		return f.name + "." + f.enumOf
	}
	return f.name
}

// wrongValue is a value of the filter that its closed list lacks.
func (f sharedFilter) wrongValue() any {
	if f.enumOf != "" {
		return []any{map[string]any{f.enumOf: f.notInList, "min": 1}}
	}
	return []string{f.notInList}
}

// with returns the arguments of a call that gives the filter value, with what
// it needs.
func (f sharedFilter) with(value any) map[string]any {
	args := map[string]any{f.name: value}
	maps.Copy(args, f.needs)
	return args
}

var sharedFilters = []sharedFilter{
	{
		name: "station_name", value: "example port", field: "StationName",
		set:  func(q *search.StationQuery) { q.StationName = "example port" },
		hint: "leave station_name out", idle: "  ", text: stationNameText,
	},
	{
		name: "services", value: []string{"universal_cartographics", "black_market"}, field: "Services",
		set: func(q *search.StationQuery) {
			q.Services = []search.StationService{search.ServiceUniversalCartographics, search.ServiceBlackMarket}
		},
		enum: anyStrings(search.AllStationServices()), notInList: "interstellar_factors",
		hint: "ask for fewer services", idle: []string{}, text: servicesText,
	},
	{
		name: "material_trader", value: []string{"raw"}, field: "MaterialTraders",
		set:  func(q *search.StationQuery) { q.MaterialTraders = []search.MaterialTrader{search.TraderRaw} },
		enum: anyStrings(search.AllMaterialTraders()), notInList: "cheese",
		hint: "allow more kinds of material_trader", idle: strs(search.AllMaterialTraders()),
		text: "Kinds of material trader; the station must have one of these.", inRows: true,
	},
	{
		name: "technology_broker", value: []string{"human"}, field: "TechBrokers",
		set:  func(q *search.StationQuery) { q.TechBrokers = []search.TechBroker{search.BrokerHuman} },
		enum: anyStrings(search.AllTechBrokers()), notInList: "thargoid",
		hint: "allow more kinds of technology_broker", idle: strs(search.AllTechBrokers()),
		text: "Kinds of technology broker; the station must have one of these.", inRows: true,
	},
	{
		name: "controlling_faction", value: "mother gaia", field: "ControllingFaction",
		set:  func(q *search.StationQuery) { q.ControllingFaction = "mother gaia" },
		hint: "leave controlling_faction out", idle: "  ", text: stationFactionStart + factionNameRead,
	},
	{
		name: "government", value: []string{"criminal", "prison_colony"}, field: "Governments",
		set: func(q *search.StationQuery) {
			q.Governments = []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony}
		},
		enum: anyStrings(search.AllGovernments()), notInList: "anarchy",
		hint: "allow more governments or leave government out", idle: strs(search.AllGovernments()), text: governmentText, inRows: true,
	},
	{
		name: "allegiance", value: []string{"federation", "thargoid"}, field: "Allegiances",
		set: func(q *search.StationQuery) {
			q.Allegiances = []search.Allegiance{search.AllegianceFederation, search.AllegianceThargoid}
		},
		enum: anyStrings(search.AllStationAllegiances()), notInList: "none",
		// No list of allegiances narrows nothing: the whole list is refused,
		// since independent is given alone.
		hint: "allow more allegiance values or leave allegiance out", idle: []string{}, text: stationAllegianceText, inRows: true,
	},
	{
		name: "body_name", value: "example 1 a", field: "BodyName",
		set:  func(q *search.StationQuery) { q.BodyName = "example 1 a" },
		hint: "leave body_name out", idle: "  ", text: stationBodyText,
	},
	{
		name: "station_types", value: []string{"planetary_port"}, field: "StationTypes",
		set:  func(q *search.StationQuery) { q.StationTypes = []search.StationType{search.StationTypePlanetaryPort} },
		enum: anyStrings(search.AllStationTypes()), notInList: "drake_class_carrier",
		hint: "allow more station_types or leave them out", idle: strs(search.AllStationTypes()), text: stationTypesText,
	},
	{
		name: "prohibited_commodity", value: "narcotics", field: "ProhibitedCommodity",
		set:  func(q *search.StationQuery) { q.ProhibitedCommodity = "narcotics" },
		hint: "leave prohibited_commodity out", idle: "  ", text: prohibitedCommodityText,
	},
	{
		name: "updated_after", value: " 2026-12-09 ", field: "UpdatedAfter",
		set: func(q *search.StationQuery) {
			q.UpdatedAfter = time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC)
		},
		hint: "give an earlier updated_after or leave it out", idle: "  ", text: updatedAfterText,
	},
	{
		// The one filter the server applies itself: Spansh is never sent it,
		// so it is not the cause of an answer for which Spansh gave no row,
		// and no hint of an empty answer names it.
		name: "carrier_docking_access", value: []string{"all", "unknown"}, field: "CarrierDockingAccesses",
		set: func(q *search.StationQuery) {
			q.CarrierDockingAccesses = []search.CarrierDockingAccess{search.DockingAll, search.DockingUnknown}
		},
		enum: anyStrings(search.AllCarrierDockingAccesses()), notInList: "Squadron Friends",
		hint: "", idle: strs(search.AllCarrierDockingAccesses()), text: carrierAccessArgumentText,
		needs:    map[string]any{"include_fleet_carriers": true},
		setNeeds: func(q *search.StationQuery) { q.IncludeFleetCarriers = true },
		inRows:   true,
	},
	{
		name: "visits", field: "Visits.Figure",
		value: []any{map[string]any{"figure": "visits_6h", "min": 20, "max": 500}, map[string]any{"figure": "trending_24h", "max": 2.5}},
		set: func(q *search.StationQuery) {
			q.Visits = []search.VisitLimit{
				{Figure: search.FigureVisits6h, Min: new(20.0), Max: new(500.0)}, {Figure: search.FigureTrending24h, Max: new(2.5)},
			}
		},
		enum: anyStrings(search.AllVisitFigures()), enumOf: "figure", notInList: "visits_1h",
		hint: "lower a min or raise a max of visits, or leave visits out", idle: []any{}, text: visitsArgumentText, inRows: true,
	},
}

// stationFilterNames are the shared filters' arguments.
func stationFilterNames() []string {
	var names []string
	for _, f := range sharedFilters {
		names = append(names, f.name)
	}
	return names
}

// The schema texts of station_name, allegiance and body_name, word for word.
const (
	stationNameText = "The station's name, for example Jameson Memorial. Matched against Spansh's station names ignoring case; " +
		"when stations carry the name in more than one spelling, every spelling is searched. An unknown name gets the closest names back. " +
		stationNameKinds
	// stationNameKinds is what the text says of the stations a search leaves
	// out. station_market's own text of station_name does not hold it.
	stationNameKinds      = "A fleet carrier or an on-foot settlement is found by its name only in a search that includes them."
	stationAllegianceText = "Allegiances of what controls the station, any of these. " +
		"independent finds the stations Spansh gives no allegiance: nearly every station of an independent faction, " +
		"but construction sites, engineers' bases, prison ships and fleet carriers have none either and can be among the rows. " +
		"independent is given alone; for it and another allegiance, search twice. A row it finds shows no allegiance."
	stationBodyText = "The body the station stands on, by its full name, for example Mercury. " +
		"Matched against Spansh's body names ignoring case; an unknown name gets the closest names back. " +
		"Spansh names no body for a station in space, so this finds stations on a surface alone."
)

// servicesText is the schema text of services, word for word: what the
// station must offer, and then what find_stations' description says of the
// services and the black markets since the game's update 4.5.0.0.
const servicesText = "Services the station must offer; it must offer every one. " + servicesUpdateText

const servicesUpdateText = "The game's update 4.5.0.0 of December 2026 removed Interstellar Factors, so no service of that name can be asked for. " +
	"record_cleaner is the Record Cleaner, the contact that clears the most serious bounties and a ship's notoriety, " +
	"found only in some systems of medium or high criminal security. " +
	"Since the game's update 4.5.0.0, released on 9 December 2026, where a black market is depends on the system's security level " +
	"and on the criminal factions in it, so a station whose record Spansh last updated before that day can be listed with black_market " +
	"though it no longer has one."

// TestSharedStationFilters checks each shared filter in each of the three
// tools, from one table: the query a call makes, the closed list, the name a
// refusal gives the argument, and the hint of an empty answer, given only when
// the call gave a value that narrows.
func TestSharedStationFilters(t *testing.T) {
	for _, f := range sharedFilters {
		for _, s := range stationSearches {
			t.Run(f.name+"/"+s.tool, func(t *testing.T) {
				given := s.args(f.with(f.value))

				// The query is the one of the call without the filter, with
				// the filter's own fields set and nothing else.
				plain, filtered := &fakeSearcher{page: s.page()}, &fakeSearcher{page: s.page()}
				cs, _ := connect(t, plain, fixedNow)
				mcptest.Answer(t, callTool(t, cs, s.tool, s.args(f.needs)))
				cs, _ = connect(t, filtered, fixedNow)
				mcptest.Answer(t, callTool(t, cs, s.tool, given))
				want := plain.lastQuery(t)
				f.set(&want)
				if got := filtered.lastQuery(t); !reflect.DeepEqual(got, want) {
					t.Errorf("query = %+v\nwant    %+v", got, want)
				}

				// The closed list, or a free string.
				p := viewOf(t, listedToolNamed(t, cs, s.tool).InputSchema).Properties[f.name]
				if f.enum == nil {
					if p.Type != "string" || p.Enum != nil || p.Default != nil {
						t.Errorf("the schema of %s is %+v, want a free string with no default", f.name, p)
					}
				} else {
					if p.Items == nil {
						t.Fatalf("%s is no list: %+v", f.name, p)
					}
					values := *p.Items
					if f.enumOf != "" {
						values = p.Items.Properties[f.enumOf]
					}
					if !reflect.DeepEqual(values.Enum, f.enum) {
						t.Errorf("the items of %s are %+v, want the enum %v", f.name, p.Items, f.enum)
					}
					none := &fakeSearcher{page: s.page()}
					cs, _ := connect(t, none, fixedNow)
					if !refusedCall(t, cs, s.tool, s.args(f.with(f.wrongValue()))) {
						t.Errorf("%s accepts %q", f.name, f.notInList)
					}
					if asked := none.startsOf(); len(asked) != 0 {
						t.Errorf("a refused %s asked the searcher %v", f.name, asked)
					}
				}

				// A refusal of the domain's names the argument, not the
				// query's field.
				refusing := &fakeSearcher{err: &search.InvalidQueryError{Field: f.field, Problem: search.ProblemNotInSet, Value: "Example"}}
				cs, _ = connect(t, refusing, fixedNow)
				wantText := "The argument " + f.argument() + ` has the value "Example", which is not one of the allowed values. ` +
					"Use one of the values the tool's input schema lists."
				if got := errorResultText(t, callTool(t, cs, s.tool, given)); got != wantText {
					t.Errorf("refusal = %q\nwant      %q", got, wantText)
				}

				// The hint.
				hint := func(args map[string]any) string {
					empty := s.page()
					empty.Stations, empty.Total = nil, 0
					cs, _ := connect(t, &fakeSearcher{page: empty}, fixedNow)
					_, got := mcptest.Answer(t, callTool(t, cs, s.tool, args))
					h, _ := got["hint"].(string)
					return h
				}
				if f.hint == "" {
					for _, value := range []any{f.value, f.idle} {
						if h := hint(s.args(f.with(value))); h == "" || strings.Contains(h, f.name) {
							t.Errorf("hint %q with %s of %v, want a hint that does not name it", h, f.name, value)
						}
					}
					return
				}
				if h := hint(given); strings.Count(h, f.hint) != 1 {
					t.Errorf("hint %q does not say %q once", h, f.hint)
				}
				if h := hint(s.args(nil)); strings.Contains(h, f.hint) {
					t.Errorf("hint %q says %q, and the call gave no %s", h, f.hint, f.name)
				}
				if h := hint(s.args(f.with(f.idle))); strings.Contains(h, f.hint) {
					t.Errorf("hint %q says %q, and %s of %v narrows nothing", h, f.hint, f.name, f.idle)
				}
			})
		}
	}
}

// refusedCall reports whether a call is refused, as an error result or a
// protocol error.
func refusedCall(t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any) bool {
	t.Helper()
	res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: args})
	return err != nil || res.IsError
}

// TestSharedStationFiltersWithRareGoods checks that a rare goods search takes
// every shared filter, and that together they reach its query as they do any
// other's.
func TestSharedStationFiltersWithRareGoods(t *testing.T) {
	args := map[string]any{}
	want := search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true}
	for _, f := range sharedFilters {
		maps.Copy(args, f.with(f.value))
		f.set(&want)
		if f.setNeeds != nil {
			f.setNeeds(&want)
		}
	}
	fake := &fakeSearcher{page: rareGoodsPage()}
	cs, _ := connect(t, fake, fixedNow)
	mcptest.Answer(t, callTool(t, cs, findCommodityMarkets, rareGoodsArgs(args)))
	if got := normalised(t, fake.lastQuery(t)); !reflect.DeepEqual(got, normalised(t, want)) {
		t.Errorf("query = %+v\nwant    %+v", got, normalised(t, want))
	}
}

// TestOrderOfRefusals checks which refusal a call with several faults gets in
// the market and the ship search: the tool's own question first, then
// updated_after, then the domain's rules, none of which reads a journal file
// or sends anything.
func TestOrderOfRefusals(t *testing.T) {
	const late = "3311-03-15"
	for _, c := range []struct {
		name, tool string
		args       map[string]any
		want       string // what the refusal starts with
	}{
		{"no_market_question_first", findCommodityMarkets, map[string]any{"updated_after": late}, "The call names no commodity and does not set rare_goods"},
		{"rare_goods_refusals_first", findCommodityMarkets, map[string]any{"rare_goods": true, "intent": "sell", "updated_after": late},
			"With rare_goods true the search is for the stations that rare goods come from"},
		{"then_updated_after_of_a_market", findCommodityMarkets, map[string]any{"commodity": "Tritium", "updated_after": late}, updatedAfterLater(late)},
		{"then_the_domain_of_a_market", findCommodityMarkets, map[string]any{"commodity": "Tritium", "updated_after": "2026-12-09"}, "The argument intent has the value"},
		{"no_ship_question_first", findShipsAndModules, map[string]any{"updated_after": late}, "The call names no ship and no module"},
		{"then_updated_after_of_a_ship", findShipsAndModules, map[string]any{"ships": []string{"  "}, "updated_after": late}, updatedAfterLater(late)},
		{"then_the_domain_of_a_ship", findShipsAndModules, map[string]any{"ships": []string{"  "}, "updated_after": "2026-12-09"}, "The argument ships has the value"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, player := answering(playerHome), atHome()
			cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
			if got := errorResultText(t, callTool(t, cs, c.tool, c.args)); !strings.HasPrefix(got, c.want) {
				t.Errorf("refusal = %q\nwant it to start %q", got, c.want)
			}
			if n, asked := player.callCount(), f.startsOf(); n != 0 || len(asked) != 0 {
				t.Errorf("the player's system was asked for %d times and the searcher asked %v, want neither", n, asked)
			}
		})
	}
}

// offerSearches are the two tools with the shared filters whose rows show what
// the station was matched on only when the call filters on it.
var offerSearches = []string{findCommodityMarkets, findShipsAndModules}

// filtersSentence is what the descriptions of the offer searches say of the
// shared filters.
const filtersSentence = "The station filters, such as services, government and material_trader, must hold together with the rest; " +
	"find_stations with station_name shows all three for a station. "

// TestSharedStationFilterTexts checks that each shared filter has one text in
// the three tools and that each text is true in the three.
func TestSharedStationFilterTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)

	t.Run("one_text_in_the_three_tools", func(t *testing.T) {
		for _, f := range sharedFilters {
			for _, s := range stationSearches {
				if got, _ := propertyDescription(t, listedToolNamed(t, cs, s.tool), f.name); got != f.text {
					t.Errorf("the text of %s's %s is\n%q\nwant\n%q", s.tool, f.name, got, f.text)
				}
			}
		}
		// The whole schemas are one too, and any property of the same name
		// in the three tools has one text: the shared arguments that are no
		// filters among them. find_commodity_markets alone says of its order
		// what is true of a price and a quantity.
		stations := viewOf(t, listedToolNamed(t, cs, findStations).InputSchema).Properties
		texts := propertyTexts(t, listedToolNamed(t, cs, findStations))
		for _, tool := range offerSearches {
			props := viewOf(t, listedToolNamed(t, cs, tool).InputSchema).Properties
			for _, f := range sharedFilters {
				if !reflect.DeepEqual(props[f.name], stations[f.name]) {
					t.Errorf("%s's %s is %+v; find_stations has %+v", tool, f.name, props[f.name], stations[f.name])
				}
			}
			for prop, text := range propertyTexts(t, listedToolNamed(t, cs, tool)) {
				if tool == findCommodityMarkets && (prop == "sort_by" || prop == "sort_direction") {
					continue
				}
				if want, ok := texts[prop]; ok && text != want {
					t.Errorf("the text of %s's %s is %q; find_stations has %q", tool, prop, text, want)
				}
			}
		}
	})

	t.Run("services_holds_what_the_update_changed", func(t *testing.T) {
		// The tag cannot take the two constants find_stations' description
		// is built from, so the text is held to them there: the same run,
		// from the end of the sentence before it to the start of the one
		// after.
		text, _ := propertyDescription(t, listedToolNamed(t, cs, findCommodityMarkets), "services")
		update, ok := strings.CutPrefix(text, "Services the station must offer; it must offer every one. ")
		if !ok || strings.HasSuffix(text, " ") {
			t.Fatalf("the text of services does not start with what the station must offer, or ends with a space: %q", text)
		}
		d := listedToolNamed(t, cs, findStations).Description
		if want := "a station by its name, or the stations on a given body's surface. " + update + " criminal is the government"; strings.Count(d, want) != 1 {
			t.Errorf("find_stations' description does not hold, once, %q: %q", want, d)
		}
		// It speaks of the station's record, since a row may show no
		// services, and never of a row.
		if strings.Contains(update, "row") {
			t.Errorf("the text of services speaks of a row, and two of the tools' rows show no services: %q", update)
		}
	})

	t.Run("station_types_names_a_switch_only_where_it_is", func(t *testing.T) {
		text, _ := propertyDescription(t, listedToolNamed(t, cs, findShipsAndModules), "station_types")
		if !strings.Contains(text, "include_settlements, in the tools that have it, adds settlements") {
			t.Errorf("the text of station_types does not say that only some tools have include_settlements: %q", text)
		}
		for _, s := range stationSearches {
			props := viewOf(t, listedToolNamed(t, cs, s.tool).InputSchema).Properties
			if _, ok := props["include_fleet_carriers"]; !ok {
				t.Errorf("%s has no include_fleet_carriers, which the text of station_types says it has", s.tool)
			}
			if _, ok := props["include_settlements"]; ok != (s.tool != findShipsAndModules) {
				t.Errorf("%s has include_settlements: %t", s.tool, ok)
			}
		}
	})

	t.Run("updated_after_is_the_records_time", func(t *testing.T) {
		text, _ := propertyDescription(t, listedToolNamed(t, cs, findCommodityMarkets), "updated_after")
		for _, want := range []string{
			"the time of the station's whole record, which a row of find_stations gives as updated_at",
			"the age of its market, shipyard or outfitting data is max_age_days', in the tools that have it",
		} {
			if !strings.Contains(text, want) {
				t.Errorf("the text of updated_after does not say %q: %q", want, text)
			}
		}
		for _, s := range stationSearches {
			// A row of find_stations always gives the time, and one of the two
			// others only when the call gives updated_after (TestMatchedOnTexts).
			tool := listedToolNamed(t, cs, s.tool)
			_, gives := rowProperties(t, tool, "stations")["updated_at"]
			always := slices.Contains(viewOf(t, tool.OutputSchema).Properties["stations"].Items.Required, "updated_at")
			_, age := viewOf(t, tool.InputSchema).Properties["max_age_days"]
			if own := s.tool == findStations; !gives || always != own || age == own {
				t.Errorf("%s's rows give updated_at: %t, always: %t, and it takes max_age_days: %t; the texts say otherwise", s.tool, gives, always, age)
			}
		}
	})

	t.Run("rows_show_what_some_ask_for", func(t *testing.T) {
		for _, tool := range offerSearches {
			listed := listedToolNamed(t, cs, tool)
			d := listed.Description
			if want := filtersSentence + "Fleet carriers "; strings.Count(d, want) != 1 {
				t.Errorf("%s's description does not hold, once and directly before the sentence on fleet carriers, %q: %q", tool, filtersSentence, d)
			}
			// A row has a property for each shared filter the request leaves
			// open, and none for one whose value the request fixes.
			row := rowProperties(t, listed, "stations")
			for _, f := range sharedFilters {
				if _, ok := row[f.name]; ok != f.inRows {
					t.Errorf("a row of %s shows %s: %t, want %t", tool, f.name, ok, f.inRows)
				}
			}
		}
		stations := listedToolNamed(t, cs, findStations)
		row := rowProperties(t, stations, "stations")
		for _, prop := range []string{"services", "government", "material_trader"} {
			if _, ok := row[prop]; !ok {
				t.Errorf("a row of find_stations shows no %s, and two descriptions say it does", prop)
			}
		}
		if _, ok := viewOf(t, stations.InputSchema).Properties["station_name"]; !ok {
			t.Error("find_stations has no station_name, which two descriptions name")
		}
		if strings.Contains(stations.Description, strings.TrimSpace(filtersSentence)) {
			t.Error("find_stations' description sends the reader to find_stations")
		}
	})
}

// TestSharedArgumentsAreTheTables checks that every argument the three tools
// share is one of sharedFilters or one that places, orders or pages a search, so a
// filter added to the shared definition is added to these tests.
func TestSharedArgumentsAreTheTables(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	var in []map[string]schemaView
	for _, s := range stationSearches {
		in = append(in, viewOf(t, listedToolNamed(t, cs, s.tool).InputSchema).Properties)
	}
	known := append(stationFilterNames(), "reference_system", "max_distance_ly", "reference_system_only",
		"large_pad_only", "max_arrival_ls", "location", "include_fleet_carriers", "limit", "page",
		"sort_by", "sort_direction", "sort_name")
	var shared []string
	for prop := range in[0] {
		_, market := in[1][prop]
		_, ships := in[2][prop]
		if market && ships {
			shared = append(shared, prop)
		}
	}
	slices.Sort(shared)
	slices.Sort(known)
	if !slices.Equal(shared, known) {
		t.Errorf("the three tools share %v\nwant %v", shared, known)
	}
}
