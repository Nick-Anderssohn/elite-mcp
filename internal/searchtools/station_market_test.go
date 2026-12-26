package searchtools_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
)

// The tests of station_market. Every station, system and commodity here is
// made up, and its name starts with Example.

// exampleMarket is a station's market as search gives it: a page of two
// entries, one for sale and one wanted, three left out, and two prohibited
// goods.
func exampleMarket() search.StationMarket {
	return search.StationMarket{
		Reference: search.System{Name: "Example System"},
		Station: search.Station{
			Name: "Example Station", Type: "Example Type", Class: search.ClassStation, SystemName: "Example System",
			DistanceLY: 1.234, ArrivalLS: 512.4, LargestPad: search.PadLarge,
			MarketUpdatedAt:       fixedNow.Add(-5*time.Hour - 30*time.Minute),
			ProhibitedCommodities: []string{"Example Narcotics", "Example Weapons"},
		},
		Commodities: []search.MarketEntry{
			{MarketOffer: search.MarketOffer{Commodity: "Example Ore", BuyPrice: 100, Supply: 50, SellPrice: 90, Demand: 1}, Category: "Example Metals"},
			{MarketOffer: search.MarketOffer{Commodity: "Example Wine", BuyPrice: 0, Supply: 0, SellPrice: 300, Demand: 500}, Category: "Example Foods"},
		},
		Total: 2, NotTraded: 3,
		Page: 0, Limit: search.DefaultMarketEntries,
	}
}

// askMarket calls station_market from Example System over a searcher that
// answers m, with args added, and returns the answer.
func askMarket(t *testing.T, m search.StationMarket, args map[string]any) (string, map[string]any) {
	t.Helper()
	cs, _ := connect(t, &fakeSearcher{market: m}, fixedNow)
	all := map[string]any{"station_name": "Example Station", "reference_system": "Example System"}
	for k, v := range args {
		all[k] = v
	}
	return mcptest.Answer(t, callTool(t, cs, stationMarket, all))
}

// rowsOf returns the commodities of an answer, failing the test when they
// are not a list.
func rowsOf(t *testing.T, got map[string]any) []map[string]any {
	t.Helper()
	list, ok := got["commodities"].([]any)
	if !ok {
		t.Fatalf("commodities = %#v, want a list", got["commodities"])
	}
	rows := make([]map[string]any, len(list))
	for i, r := range list {
		rows[i], _ = r.(map[string]any)
	}
	return rows
}

func TestStationMarketBuildsQuery(t *testing.T) {
	ask := func(t *testing.T, args map[string]any) search.StationMarketQuery {
		t.Helper()
		f := &fakeSearcher{market: exampleMarket()}
		cs, _ := connect(t, f, fixedNow)
		mcptest.Answer(t, callTool(t, cs, stationMarket, args))
		return f.lastMarketQuery(t)
	}
	t.Run("as_typed", func(t *testing.T) {
		// The service resolves the name and trims both; the tool passes
		// them on as typed.
		q := ask(t, map[string]any{"station_name": " example station ", "reference_system": " Example System "})
		if q.StationName != " example station " || q.ReferenceSystem != " Example System " {
			t.Errorf("StationName, ReferenceSystem = %q, %q; want them as typed", q.StationName, q.ReferenceSystem)
		}
	})
	t.Run("defaults", func(t *testing.T) {
		// Whether the SDK filled a schema default in or not, the query must
		// normalise to the same as one that names only the station and the
		// system.
		q := ask(t, map[string]any{"station_name": "Example Station", "reference_system": "Example System"})
		got, err := q.Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		want, err := search.StationMarketQuery{ReferenceSystem: "Example System", StationName: "Example Station"}.Normalize()
		if err != nil {
			t.Fatalf("Normalize: %v", err)
		}
		if got != want {
			t.Errorf("normalised query = %+v, want %+v", got, want)
		}
		if got.Limit != search.DefaultMarketEntries || got.Page != 0 || got.IncludeFleetCarriers || got.IncludeSettlements {
			t.Errorf("query = %+v, want limit %d, page 0 and both switches false", got, search.DefaultMarketEntries)
		}
	})
	t.Run("switches", func(t *testing.T) {
		for _, c := range []struct{ carriers, settlements bool }{{true, false}, {false, true}, {true, true}} {
			q := ask(t, map[string]any{"station_name": "Example Station", "reference_system": "Example System",
				"include_fleet_carriers": c.carriers, "include_settlements": c.settlements})
			if q.IncludeFleetCarriers != c.carriers || q.IncludeSettlements != c.settlements {
				t.Errorf("IncludeFleetCarriers, IncludeSettlements = %t, %t; want %t, %t",
					q.IncludeFleetCarriers, q.IncludeSettlements, c.carriers, c.settlements)
			}
		}
	})
	t.Run("page_and_limit", func(t *testing.T) {
		q := ask(t, map[string]any{"station_name": "Example Station", "reference_system": "Example System", "limit": 20, "page": 3})
		if q.Limit != 20 || q.Page != 3 {
			t.Errorf("Limit, Page = %d, %d; want 20, 3", q.Limit, q.Page)
		}
	})
}

func TestStationMarketBuildsOutput(t *testing.T) {
	t.Run("the_station", func(t *testing.T) {
		_, got := askMarket(t, exampleMarket(), nil)
		if got["reference_system"] != "Example System" {
			t.Errorf("reference_system = %v, want Example System", got["reference_system"])
		}
		want := map[string]any{
			"name": "Example Station", "system": "Example System", "type": "Example Type", "kind": "station",
			"distance_ly": 1.23, "arrival_ls": 512.0, "largest_pad": "large", "planetary": false,
		}
		if !reflect.DeepEqual(got["station"], want) {
			t.Errorf("station = %v, want %v", got["station"], want)
		}
		if got["page"] != 0.0 || got["data_source"] != searchDataSource {
			t.Errorf("page, data_source = %v, %v; want 0, the searches' own", got["page"], got["data_source"])
		}
		for _, prop := range []string{"reference_is_player_location", "player_location_seen_at", "player_location_age_seconds"} {
			if _, ok := got[prop]; ok {
				t.Errorf("an answer from a named system has %s", prop)
			}
		}
	})
	t.Run("rows", func(t *testing.T) {
		_, got := askMarket(t, exampleMarket(), nil)
		want := []map[string]any{
			{"commodity": "Example Ore", "category": "Example Metals", "for_sale": true, "buy_price_cr": 100.0, "supply": 50.0,
				"wanted": false, "sell_price_cr": 90.0, "demand": 1.0},
			{"commodity": "Example Wine", "category": "Example Foods", "for_sale": false, "buy_price_cr": 0.0, "supply": 0.0,
				"wanted": true, "sell_price_cr": 300.0, "demand": 500.0},
		}
		if rows := rowsOf(t, got); !reflect.DeepEqual(rows, want) {
			t.Errorf("commodities = %v\nwant %v", rows, want)
		}
		if got["total"] != 2.0 || got["not_traded"] != 3.0 {
			t.Errorf("total, not_traded = %v, %v; want 2, 3", got["total"], got["not_traded"])
		}
		for _, prop := range []string{"next_page", "hint"} {
			if _, ok := got[prop]; ok {
				t.Errorf("a whole market on one page has %s: %v", prop, got[prop])
			}
		}
	})
	t.Run("zero_figures_shown", func(t *testing.T) {
		m := exampleMarket()
		m.Commodities = []search.MarketEntry{{MarketOffer: search.MarketOffer{Commodity: "Example Gift", Supply: 5}}}
		m.Total, m.NotTraded = 1, 0
		_, got := askMarket(t, m, nil)
		row := rowsOf(t, got)[0]
		for prop, want := range map[string]any{
			"buy_price_cr": 0.0, "sell_price_cr": 0.0, "demand": 0.0, "supply": 5.0, "for_sale": true, "wanted": false,
		} {
			if v, ok := row[prop]; !ok || v != want {
				t.Errorf("%s = %v (present %t), want %v shown", prop, v, ok, want)
			}
		}
		if _, ok := row["category"]; ok {
			t.Errorf("a commodity with no category has one: %v", row)
		}
		for prop, want := range map[string]any{"other_stations_named": 0.0, "not_traded": 0.0, "page": 0.0} {
			if v, ok := got[prop]; !ok || v != want {
				t.Errorf("%s = %v (present %t), want %v shown", prop, v, ok, want)
			}
		}
	})
	t.Run("rare_marks", func(t *testing.T) {
		m := exampleMarket()
		m.Commodities[0].Rare, m.Commodities[0].HomeStation = true, true
		_, got := askMarket(t, m, nil)
		rows := rowsOf(t, got)
		if rows[0]["rare_good"] != true || rows[0]["home_station"] != true {
			t.Errorf("rare_good, home_station = %v, %v; want true, true", rows[0]["rare_good"], rows[0]["home_station"])
		}
		for _, prop := range []string{"rare_good", "home_station"} {
			if _, ok := rows[1][prop]; ok {
				t.Errorf("a commodity Spansh does not mark has %s", prop)
			}
		}
	})
	t.Run("market_time", func(t *testing.T) {
		_, got := askMarket(t, exampleMarket(), nil)
		if want := fixedNow.Add(-5*time.Hour - 30*time.Minute).Format(time.RFC3339); got["market_updated_at"] != want {
			t.Errorf("market_updated_at = %v, want %s", got["market_updated_at"], want)
		}
		if got["market_age_hours"] != 5.0 {
			t.Errorf("market_age_hours = %v, want 5", got["market_age_hours"])
		}
		m := exampleMarket()
		m.Station.MarketUpdatedAt = fixedNow.Add(time.Minute) // a clock behind Spansh's
		_, got = askMarket(t, m, nil)
		if v, ok := got["market_age_hours"]; !ok || v != 0.0 {
			t.Errorf("market_age_hours = %v (present %t), want 0 shown", v, ok)
		}
		m = exampleMarket()
		m.Station.MarketUpdatedAt = fixedNow.Add(searchtools.FutureSkew + time.Second) // a bad record
		_, got = askMarket(t, m, nil)
		if v, ok := got["market_age_hours"]; ok {
			t.Errorf("market_age_hours = %v for a time beyond the skew, want it absent", v)
		}
		if want := m.Station.MarketUpdatedAt.Format(time.RFC3339); got["market_updated_at"] != want {
			t.Errorf("market_updated_at = %v, want %s kept", got["market_updated_at"], want)
		}
	})
	t.Run("no_market_time", func(t *testing.T) {
		m := exampleMarket()
		m.Station.MarketUpdatedAt = time.Time{}
		_, got := askMarket(t, m, nil)
		for _, prop := range []string{"market_updated_at", "market_age_hours"} {
			if _, ok := got[prop]; ok {
				t.Errorf("an answer with no market time has %s: %v", prop, got[prop])
			}
		}
	})
	t.Run("prohibited", func(t *testing.T) {
		_, got := askMarket(t, exampleMarket(), nil)
		want := []any{"Example Narcotics", "Example Weapons"}
		if !reflect.DeepEqual(got["prohibited_commodities"], want) {
			t.Errorf("prohibited_commodities = %v, want %v", got["prohibited_commodities"], want)
		}
		for _, prop := range []string{"prohibited_note", "prohibited_commodities_omitted"} {
			if _, ok := got[prop]; ok {
				t.Errorf("an answer with a whole prohibited list has %s", prop)
			}
		}
	})
	t.Run("prohibited_omitted", func(t *testing.T) {
		m := exampleMarket()
		m.Station.ProhibitedCommoditiesOmitted = 3
		_, got := askMarket(t, m, nil)
		if got["prohibited_commodities_omitted"] != 3.0 {
			t.Errorf("prohibited_commodities_omitted = %v, want 3", got["prohibited_commodities_omitted"])
		}
	})
	t.Run("no_prohibited_list", func(t *testing.T) {
		for _, list := range [][]string{nil, {}} {
			m := exampleMarket()
			m.Station.ProhibitedCommodities = list
			_, got := askMarket(t, m, nil)
			if _, ok := got["prohibited_commodities"]; ok {
				t.Errorf("an answer with no prohibited list has prohibited_commodities: %v", got["prohibited_commodities"])
			}
			if got["prohibited_note"] != prohibitedNoteWords {
				t.Errorf("prohibited_note = %v, want %q", got["prohibited_note"], prohibitedNoteWords)
			}
		}
	})
	t.Run("next_page", func(t *testing.T) {
		m := exampleMarket()
		m.Total, m.Limit, m.Page = 5, 2, 1
		_, got := askMarket(t, m, map[string]any{"limit": 2, "page": 1})
		if got["next_page"] != 2.0 || got["page"] != 1.0 {
			t.Errorf("page, next_page = %v, %v; want 1, 2", got["page"], got["next_page"])
		}
		m.Page, m.Commodities = 2, m.Commodities[:1]
		_, got = askMarket(t, m, map[string]any{"limit": 2, "page": 2})
		if _, ok := got["next_page"]; ok {
			t.Errorf("the last page has next_page %v", got["next_page"])
		}
	})
	t.Run("past_the_end", func(t *testing.T) {
		m := exampleMarket()
		m.Total, m.Limit, m.Page, m.Commodities = 5, 2, 7, nil
		text, got := askMarket(t, m, map[string]any{"limit": 2, "page": 7})
		want := "Page 7 is past the end: 5 commodities are for sale or wanted at this station, on pages 0 to 2. Ask for an earlier page."
		if got["hint"] != want {
			t.Errorf("hint = %v, want %q", got["hint"], want)
		}
		if !strings.Contains(text, `"commodities":[]`) {
			t.Errorf("an empty page's commodities is not an empty list: %s", text)
		}
		if _, ok := got["next_page"]; ok {
			t.Errorf("a page past the end has next_page %v", got["next_page"])
		}
	})
	t.Run("nothing_for_sale_or_wanted", func(t *testing.T) {
		m := exampleMarket()
		m.Total, m.NotTraded, m.Commodities = 0, 320, nil
		_, got := askMarket(t, m, nil)
		want := "Spansh lists 320 commodities at this station, and none of them is for sale or wanted as Spansh last had them, so none is shown."
		if got["hint"] != want {
			t.Errorf("hint = %v, want %q", got["hint"], want)
		}
	})
	t.Run("no_market", func(t *testing.T) {
		m := exampleMarket()
		m.Total, m.NotTraded, m.Commodities = 0, 0, nil
		m.Station.MarketUpdatedAt = time.Time{}
		_, got := askMarket(t, m, nil)
		if want := "Spansh holds no market for this station, so no commodity is shown."; got["hint"] != want {
			t.Errorf("hint = %v, want %q", got["hint"], want)
		}
		if len(rowsOf(t, got)) != 0 {
			t.Errorf("an answer with no market lists commodities: %v", got["commodities"])
		}
	})
	t.Run("others_named", func(t *testing.T) {
		m := exampleMarket()
		m.OthersNamed = 1
		_, got := askMarket(t, m, nil)
		if got["other_stations_named"] != 1.0 {
			t.Errorf("other_stations_named = %v, want 1", got["other_stations_named"])
		}
	})
}

// searchDataSource is the data_source of every search, as a model reads it.
const searchDataSource = "Spansh (spansh.co.uk). The data is reported by players through community tools, so it can be hours or days old."

// The texts of an error of station_market, as a model reads them.
const (
	noStationOfTheName = `Spansh's station name lookup offers "Example Station", but its station search found no station of that name among the kinds searched.`
	noMarketRead       = " No market was read."
)

func TestStationMarketErrorWording(t *testing.T) {
	for _, c := range []struct {
		name string
		args map[string]any
		err  error
		want string
	}{
		{"both_kinds_left_out", nil,
			&search.NoStationOfTheNameError{Name: "Example Station"},
			noStationOfTheName + " Fleet carriers are searched only with include_fleet_carriers true, and Odyssey settlements only with include_settlements true: " +
				"if the user means one, call again with that switch." + noMarketRead},
		{"carriers_left_out", map[string]any{"include_settlements": true},
			&search.NoStationOfTheNameError{Name: "Example Station", IncludeSettlements: true},
			noStationOfTheName + " Fleet carriers are searched only with include_fleet_carriers true: if the user means one, call again with it." + noMarketRead},
		{"settlements_left_out", map[string]any{"include_fleet_carriers": true},
			&search.NoStationOfTheNameError{Name: "Example Station", IncludeFleetCarriers: true},
			noStationOfTheName + " Odyssey settlements are searched only with include_settlements true: if the user means one, call again with it." + noMarketRead},
		{"every_kind_searched", map[string]any{"include_fleet_carriers": true, "include_settlements": true},
			&search.NoStationOfTheNameError{Name: "Example Station", IncludeFleetCarriers: true, IncludeSettlements: true},
			noStationOfTheName + " Check the name with the user." + noMarketRead},
		{"unknown_station", nil,
			&search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Exampel Station", Suggestions: []string{"Example Station"}},
			`No station is named "Exampel Station". The closest names Spansh lists are: "Example Station". ` +
				"If one of them is what the user meant, call again with that name; otherwise check the name with the user."},
		{"unknown_system", nil,
			&search.UnknownSystemError{Field: "ReferenceSystem", Name: "Example System", Candidates: []string{"Example Systems"}},
			`No system is named exactly "Example System". Spansh offered these names instead: "Example Systems". ` +
				"If one of them is the system the user meant, call again with it as reference_system; otherwise check the spelling with the user."},
		{"blank_station_name", map[string]any{"station_name": "   "}, nil,
			`The argument station_name has the value "   ", which is empty, and a value is required. Give it a value and call again.`},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeSearcher{market: exampleMarket(), err: c.err}
			cs, logs := connect(t, f, fixedNow)
			args := map[string]any{"station_name": "Example Station", "reference_system": "Example System"}
			for k, v := range c.args {
				args[k] = v
			}
			if got := errorResultText(t, callTool(t, cs, stationMarket, args)); got != c.want {
				t.Errorf("\n got: %s\nwant: %s", got, c.want)
			}
			calls := logs.ToolCalls(t)
			if len(calls) != 1 || calls[0]["outcome"] != "error" {
				t.Errorf("tool call log lines = %v, want one error", calls)
			}
			if c.err == nil {
				if got := f.startsOf(); len(got) != 0 {
					t.Errorf("a refused call reached the searcher from %v", got)
				}
			}
		})
	}
	t.Run("from_the_players_system", func(t *testing.T) {
		// The error is worded as for a named system: it carries nothing read
		// from the journal.
		f := answering(playerHome)
		f.err = &search.NoStationOfTheNameError{Name: "Example Station"}
		cs, _ := connectWithPlayer(t, f, fixedNow, atHome().system)
		got := errorResultText(t, callTool(t, cs, stationMarket, map[string]any{"station_name": "Example Station"}))
		if !strings.HasPrefix(got, noStationOfTheName) || !strings.HasSuffix(got, noMarketRead) {
			t.Errorf("the error from the player's system is %q", got)
		}
	})
}

// The words of contract 5 of station_market, as a model reads them.
const (
	stationMarketDescriptionWords = "Gives the commodity market of one Elite Dangerous station, found by its name: " +
		"the commodities it sells and buys, each with its category, prices, supply and demand, and the goods Spansh lists the station as prohibiting. " +
		"station_name is matched as find_stations matches it. " +
		"Fleet carriers and Odyssey on-foot settlements are left out unless include_fleet_carriers or include_settlements is true. " +
		"For a fleet carrier, station says who may dock in carrier_docking_access; unknown there does not mean open. " +
		"When more than one station of the kinds searched carries the name, the answer is the one nearest reference_system, " +
		"and other_stations_named counts the others: find_stations with station_name lists them, " +
		"and to read the market of another, name a system near it in reference_system. " +
		"A commodity is for_sale when its supply is above 0: the station sells it, and buy_price_cr is what the player pays per unit. " +
		"It is wanted when its demand is 2 or more: the station buys it, and sell_price_cr is what the player is paid per unit. " +
		"Spansh lists a commodity the station sells with a demand of 1, which is no demand. " +
		"Spansh can list commodities at a station that are neither for sale nor wanted: they are left out, and not_traded counts them. " +
		"total is how many commodities are for sale or wanted; they come ordered by category and then by name, in pages of at most limit, " +
		"and next_page, when present, is the page to ask for next. " +
		"rare_good and home_station are Spansh's marks of a rare good and of the station it comes from. " +
		"prohibited_commodities are the goods Spansh lists the station as prohibiting, as Spansh names them. " +
		"Spansh has such a list for only some stations: when it has none for this one, prohibited_note says so, " +
		"and that does not mean that the station prohibits nothing. " +
		"Spansh holds no galactic average price, so none is shown. " +
		"The data comes from Spansh and is reported by players, so it can be hours or days old: " +
		"market_updated_at and market_age_hours say when the market was last reported, and an answer should say how old its data is. " +
		"An age is absent when its time lies over five minutes in the future: it is then unknown, and an answer should say so. " +
		"When Spansh holds no market for the station, the answer lists no commodity and hint says so. " +
		referenceSystemSentence + "\n" +
		`Example: {"station_name": "Daedalus", "reference_system": "Sol"}` + "\n" +
		`Example: {"station_name": "Abraham Lincoln"}`
	prohibitedNoteWords = "Spansh lists no prohibited goods for this station. That does not mean it prohibits none: " +
		"Spansh has such a list for only some stations."
	stationMarketReferenceWords = "The star system to measure distance from, by its exact name, for example Sol; " +
		"when more than one station carries the name, the one nearest this system is shown. " +
		"Left out, the search starts from the system the player is in, where the game's journal last placed them, and that system's name is sent to Spansh."
)

// stationMarketAnswerTexts are the schema texts of contract 5.3, keyed as
// schemaTexts keys them. The station's ten properties keep the texts of
// the station searches' rows, and rare_good and home_station those of
// find_commodity_markets' row, which TestStationMarketTexts compares
// separately.
var stationMarketAnswerTexts = map[string]string{
	"reference_system":               "The canonical name of the system the search measured distance from.",
	"station":                        "The station whose market this is: of the stations that carry station_name, the one nearest reference_system.",
	"other_stations_named":           "How many other stations of the kinds searched carry the name, 0 when none does. find_stations with station_name lists them.",
	"market_updated_at":              "When the station's market data was last reported, in UTC (RFC 3339). Absent when Spansh gives no time for it.",
	"market_age_hours":               "Whole hours since market_updated_at. Absent with it, and when it lies more than five minutes in the future: the age is then unknown.",
	"commodities":                    "The commodities that are for sale or wanted at the station, ordered by category and then by name: those of this page. Empty when there are none, or the page is past the end.",
	"commodities.commodity":          "Spansh's name for the commodity.",
	"commodities.category":           "Spansh's name for the commodity's category. Absent when Spansh gives none.",
	"commodities.for_sale":           "True when the supply is above 0: the station sells the commodity.",
	"commodities.buy_price_cr":       "Credits per unit the player pays, as Spansh last had it. It can be 0.",
	"commodities.supply":             "Units the station has to sell, as Spansh last had it.",
	"commodities.wanted":             "True when the demand is 2 or more: the station buys the commodity. Spansh lists a commodity the station sells with a demand of 1, which is no demand.",
	"commodities.sell_price_cr":      "Credits per unit the player is paid, as Spansh last had it. It can be 0.",
	"commodities.demand":             "Units the station will buy, as Spansh last had it. A demand of 1 is no demand.",
	"total":                          "How many commodities are for sale or wanted at the station, over every page.",
	"not_traded":                     "How many more commodities Spansh lists at the station with no supply and a demand below 2: they are neither for sale nor wanted, and are left out.",
	"prohibited_commodities":         "The goods Spansh lists the station as prohibiting, as Spansh names them, in Spansh's order: at most 25. Absent when Spansh lists none, which does not mean that the station prohibits nothing.",
	"prohibited_commodities_omitted": "How many more prohibited goods Spansh lists for the station than prohibited_commodities holds. Present only then.",
	"prohibited_note":                "Present exactly when prohibited_commodities is absent: that Spansh lists no prohibited goods for the station, which does not mean that it prohibits none.",
	"page":                           "This page, from 0.",
	"next_page":                      "The page to ask for next. Absent when there are no more commodities.",
	"hint":                           "Advice on the answer: present only when commodities is empty.",
	"data_source":                    "Where the data comes from.",
}

// stationProps are the ten properties of the station an answer gives, as a
// row of the station searches gives them; the last two are a fleet carrier's
// alone.
var stationProps = []string{"name", "system", "type", "kind", "distance_ly", "arrival_ls", "largest_pad", "planetary",
	"carrier_docking_access", "carrier_record_updated_at"}

func TestStationMarketTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{market: exampleMarket()}, fixedNow)
	tool := listedToolNamed(t, cs, stationMarket)
	in := propertyTexts(t, tool)
	out := schemaTexts(t, tool.OutputSchema)

	t.Run("description", func(t *testing.T) {
		if tool.Description != stationMarketDescriptionWords {
			t.Errorf("the description is\n%q\nwant\n%q", tool.Description, stationMarketDescriptionWords)
		}
	})

	t.Run("numbers_come_from_search", func(t *testing.T) {
		// "above 0" stands for at least DefaultMinSupply.
		if search.DefaultMinSupply != 1 {
			t.Errorf("search.DefaultMinSupply is %d: the texts say a commodity is for sale when its supply is above 0", search.DefaultMinSupply)
		}
		d := tool.Description
		for _, want := range []string{
			fmt.Sprintf("its demand is %d or more", search.DefaultMinDemand),
			fmt.Sprintf("with a demand of %d, which is no demand", search.DefaultMinDemand-1),
		} {
			if !strings.Contains(d, want) {
				t.Errorf("the description lacks %q, built from search.DefaultMinDemand: %q", want, d)
			}
		}
		for prop, want := range map[string]string{
			"commodities.wanted":     fmt.Sprintf("the demand is %d or more", search.DefaultMinDemand),
			"commodities.demand":     fmt.Sprintf("A demand of %d is no demand", search.DefaultMinDemand-1),
			"not_traded":             fmt.Sprintf("a demand below %d", search.DefaultMinDemand),
			"prohibited_commodities": fmt.Sprintf("at most %d.", search.MaxProhibitedCommodities),
		} {
			if !strings.Contains(out[prop], want) {
				t.Errorf("the text of %s lacks %q, built from search's constant: %q", prop, want, out[prop])
			}
		}
	})

	t.Run("schema_texts", func(t *testing.T) {
		for prop, want := range stationMarketAnswerTexts {
			if out[prop] != want {
				t.Errorf("the text of %s is\n%q\nwant\n%q", prop, out[prop], want)
			}
		}
		if in["reference_system"] != stationMarketReferenceWords {
			t.Errorf("the text of reference_system is\n%q\nwant\n%q", in["reference_system"], stationMarketReferenceWords)
		}
		stations := propertyTexts(t, listedToolNamed(t, cs, findStations))
		for _, prop := range []string{"include_fleet_carriers", "include_settlements", "limit", "page"} {
			if in[prop] == "" || in[prop] != stations[prop] {
				t.Errorf("the text of %s is %q, want find_stations' %q", prop, in[prop], stations[prop])
			}
		}
		markets := schemaTexts(t, listedToolNamed(t, cs, findCommodityMarkets).OutputSchema)
		for _, prop := range []string{"rare_good", "home_station"} {
			if got, want := out["commodities."+prop], markets["stations."+prop]; got == "" || got != want {
				t.Errorf("the text of commodities.%s is %q, want find_commodity_markets' %q", prop, got, want)
			}
		}
		rows := schemaTexts(t, listedToolNamed(t, cs, findStations).OutputSchema)
		for _, prop := range stationProps {
			if got, want := out["station."+prop], rows["stations."+prop]; got != want {
				t.Errorf("the text of station.%s is %q, want find_stations' %q", prop, got, want)
			}
		}
	})

	t.Run("station_name_as_find_stations", func(t *testing.T) {
		// Word for word, but for the sentence find_stations' text ends with,
		// on the kinds of station a search leaves out: station_market says
		// that in its description.
		text, _ := propertyDescription(t, listedToolNamed(t, cs, findStations), "station_name")
		want, ok := strings.CutSuffix(text, " "+stationNameKinds)
		if !ok {
			t.Fatalf("find_stations' text of station_name does not end with %q: %q", stationNameKinds, text)
		}
		if in["station_name"] == "" || in["station_name"] != want {
			t.Errorf("the text of station_name is %q, want find_stations' %q", in["station_name"], want)
		}
	})

	t.Run("never_says_nothing_is_prohibited", func(t *testing.T) {
		// The checker itself catches a text that says so, and passes one
		// that says it does not mean so.
		if len(nothingProhibitedClaims("Spansh lists none for it, so it prohibits nothing.")) != 1 {
			t.Fatal("the check does not catch a text that says the station prohibits nothing")
		}
		if len(nothingProhibitedClaims("That does not mean it prohibits none: Spansh has such a list for only some.")) != 0 {
			t.Fatal("the check catches a text that says it does not mean the station prohibits none")
		}

		texts := map[string]string{"description": tool.Description}
		for prop, text := range in {
			texts["input "+prop] = text
		}
		for prop, text := range out {
			texts["answer "+prop] = text
		}
		// The answers of the four cases of an answer's fixed texts, each with
		// no prohibited list, so that prohibited_note is among them.
		for name, change := range map[string]func(*search.StationMarket){
			"rows":         func(*search.StationMarket) {},
			"past_the_end": func(m *search.StationMarket) { m.Total, m.Page, m.Limit, m.Commodities = 5, 7, 2, nil },
			"not_traded":   func(m *search.StationMarket) { m.Total, m.NotTraded, m.Commodities = 0, 320, nil },
			"no_market":    func(m *search.StationMarket) { m.Total, m.NotTraded, m.Commodities = 0, 0, nil },
		} {
			m := exampleMarket()
			m.Station.ProhibitedCommodities = nil
			change(&m)
			text, got := askMarket(t, m, nil)
			if got["prohibited_note"] == nil {
				t.Errorf("the answer %s has no prohibited_note: %s", name, text)
			}
			texts["the answer "+name] = text
		}
		for _, sw := range []struct{ carriers, settlements bool }{{false, false}, {true, false}, {false, true}, {true, true}} {
			f := &fakeSearcher{err: &search.NoStationOfTheNameError{Name: "Example Station", IncludeFleetCarriers: sw.carriers, IncludeSettlements: sw.settlements}}
			ecs, _ := connect(t, f, fixedNow)
			texts[fmt.Sprintf("the error with carriers %t and settlements %t", sw.carriers, sw.settlements)] = errorResultText(t,
				callTool(t, ecs, stationMarket, map[string]any{"station_name": "Example Station", "reference_system": "Example System"}))
		}
		for name, text := range texts {
			for _, claim := range nothingProhibitedClaims(text) {
				t.Errorf("%s says that a station prohibits nothing: %q", name, claim)
			}
		}
	})
}

// nothingProhibitedClaims returns each sentence of text that says, in words
// that do not follow "does not mean" in the same sentence, that a station
// prohibits nothing.
func nothingProhibitedClaims(text string) []string {
	var claims []string
	for _, sentence := range strings.FieldsFunc(text, func(r rune) bool { return r == '.' || r == '\n' }) {
		lower := strings.ToLower(sentence)
		for _, words := range []string{"prohibits nothing", "prohibits none", "bans nothing", "nothing is prohibited"} {
			for i := strings.Index(lower, words); i >= 0; {
				if !strings.Contains(lower[:i], "does not mean") {
					claims = append(claims, strings.TrimSpace(sentence))
				}
				next := strings.Index(lower[i+1:], words)
				if next < 0 {
					break
				}
				i += 1 + next
			}
		}
	}
	return claims
}

func testStationMarketSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{market: exampleMarket()}, fixedNow)
	tool := listedToolNamed(t, cs, stationMarket)
	schema := viewOf(t, tool.InputSchema)
	props := schema.Properties
	zero := search.StationMarketQuery{}

	// station_name is required by the schema; reference_system may be left
	// out, for the player's system.
	if !slices.Equal(schema.Required, []string{"station_name"}) {
		t.Errorf("required = %v, want only station_name", schema.Required)
	}
	wantProps := []string{"station_name", "reference_system", "include_fleet_carriers", "include_settlements", "limit", "page"}
	if len(props) != len(wantProps) {
		t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
	}
	for _, name := range wantProps {
		if _, ok := props[name]; !ok {
			t.Errorf("input has no property %q", name)
		}
	}
	for _, name := range []string{"station_name", "reference_system"} {
		if p := props[name]; p.Type != "string" || p.Enum != nil || p.Default != nil {
			t.Errorf("%s = %+v, want a free string with no default", name, p)
		}
	}
	limit := props["limit"]
	if limit.Maximum == nil || *limit.Maximum != search.MaxMarketEntries {
		t.Errorf("limit maximum = %v, want %d", limit.Maximum, search.MaxMarketEntries)
	}
	if limit.Minimum == nil || *limit.Minimum != 1 {
		t.Errorf("limit minimum = %v, want 1", limit.Minimum)
	}
	if limit.Default != float64(search.DefaultMarketEntries) {
		t.Errorf("limit default = %v, want %d", limit.Default, search.DefaultMarketEntries)
	}
	page := props["page"]
	if page.Minimum == nil || *page.Minimum != 0 || page.Default != float64(zero.Page) {
		t.Errorf("page minimum, default = %v, %v; want 0, %d", page.Minimum, page.Default, zero.Page)
	}
	for name, want := range map[string]bool{
		"include_fleet_carriers": zero.IncludeFleetCarriers,
		"include_settlements":    zero.IncludeSettlements,
	} {
		if props[name].Default != want {
			t.Errorf("%s default = %v, want %v", name, props[name].Default, want)
		}
	}

	answer := viewOf(t, tool.OutputSchema)
	wantAnswer := []string{"reference_system", "reference_is_player_location", "player_location_seen_at", "player_location_age_seconds",
		"station", "other_stations_named", "market_updated_at", "market_age_hours", "commodities", "total", "not_traded",
		"prohibited_commodities", "prohibited_commodities_omitted", "prohibited_note", "page", "next_page", "hint", "data_source"}
	if len(answer.Properties) != len(wantAnswer) {
		t.Errorf("the answer has %d properties, want %d: %v", len(answer.Properties), len(wantAnswer), answer.Properties)
	}
	for _, name := range wantAnswer {
		if _, ok := answer.Properties[name]; !ok {
			t.Errorf("the answer has no property %q", name)
		}
	}
	station := answer.Properties["station"]
	if len(station.Properties) != len(stationProps) {
		t.Errorf("the station has %d properties, want %d: %v", len(station.Properties), len(stationProps), station.Properties)
	}
	for _, name := range stationProps {
		if _, ok := station.Properties[name]; !ok {
			t.Errorf("the station has no property %q", name)
		}
	}
	row := answer.Properties["commodities"].Items
	if row == nil {
		t.Fatal("commodities is not a list")
	}
	wantRow := []string{"commodity", "category", "for_sale", "buy_price_cr", "supply", "wanted", "sell_price_cr", "demand", "rare_good", "home_station"}
	if len(row.Properties) != len(wantRow) {
		t.Errorf("a commodity has %d properties, want %d: %v", len(row.Properties), len(wantRow), row.Properties)
	}
	for _, name := range wantRow {
		if _, ok := row.Properties[name]; !ok {
			t.Errorf("a commodity has no property %q", name)
		}
	}
}

func testStationMarketDescriptionRules(t *testing.T) {
	fake := &fakeSearcher{market: exampleMarket()}
	player := atHome()
	cs, _ := connectWithPlayer(t, fake, fixedNow, player.system)
	d := listedToolNamed(t, cs, stationMarket).Description

	if len(d) > 3999 {
		t.Errorf("description is %d bytes, want at most 3999", len(d))
	}
	for i, r := range d {
		if r > 127 {
			t.Errorf("description holds a character that is not ASCII at %d: %q", i, r)
		}
	}
	if !strings.HasPrefix(d, "Gives the commodity market of one Elite Dangerous station") {
		t.Errorf("description does not start with what the tool gives: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok {
		t.Fatalf("description does not end with example calls: %q", d)
	}
	if n := strings.Count(body, ". ") + 1; n < 4 || !strings.HasSuffix(body, ".") {
		t.Errorf("description body has %d sentences, want at least 4 ending in a full stop: %q", n, body)
	}
	for _, want := range []string{
		"fleet carriers", "settlements", "left out unless", // what is left out
		"other_stations_named", "not_traded", "prohibited_note", // what is counted, and what is not said
		"reported by players", "market_updated_at", "market_age_hours", // the data's age
		"reference_system may be left out", "sent to spansh", // where a search starts
	} {
		if !strings.Contains(strings.ToLower(body), want) {
			t.Errorf("description does not say %q", want)
		}
	}

	// Two examples, each a call the tool accepts: the first names
	// reference_system, the second names none and starts from the player's
	// system.
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	for i, line := range lines {
		var args map[string]any
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			t.Fatalf("example %d is not a JSON object: %v: %q", i, err, line)
		}
		if _, ok := args["reference_system"]; ok != (i == 0) {
			t.Errorf("example %d names reference_system %t, want %t: %q", i, ok, i == 0, line)
		}
		if _, ok := args["station_name"]; !ok {
			t.Errorf("example %d names no station: %q", i, line)
		}
		mcptest.Answer(t, callTool(t, cs, stationMarket, args))
	}
	if n := player.callCount(); n != 1 {
		t.Errorf("the player's system was asked for %d times, want once, for the second example", n)
	}
}

func testStationMarketLargestAnswerFitsBudget(t *testing.T) {
	text, _ := largestStationMarketAnswer(t)
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// largestStationMarketAnswer returns the text and the decoded answer of the
// largest answer station_market can give: a fleet carrier with the widest
// docking access and a record date, the most commodities and prohibited goods,
// every number at its widest, names longer than any in the game, and the
// player's location.
func largestStationMarketAnswer(t *testing.T) (string, map[string]any) {
	t.Helper()
	// The longest commodity name measured has 34 characters and the longest
	// category 20; these are longer, so the bound holds with room to spare.
	long := strings.Repeat("W", 60)
	const figure = 9_999_999_999
	m := search.StationMarket{
		Reference: search.System{Name: long},
		Station: search.Station{
			Name: long, Type: long, Class: search.ClassFleetCarrier, SystemName: long,
			DistanceLY: 12345.67, ArrivalLS: 9999999, Planetary: true, LargestPad: search.PadUnknown,
			CarrierDockingAccess: widestDockingAccess(), UpdatedAt: fixedNow.Add(-99999 * time.Hour),
			MarketUpdatedAt:              fixedNow.Add(-99999 * time.Hour),
			ProhibitedCommoditiesOmitted: 99,
		},
		// total is one figure longer than not_traded, so that page 999 of
		// MaxMarketEntries has a next page.
		Total: 999_999, NotTraded: 99_999, OthersNamed: 9_999,
		Page: 999, Limit: search.MaxMarketEntries,
	}
	for range search.MaxMarketEntries {
		m.Commodities = append(m.Commodities, search.MarketEntry{
			MarketOffer: search.MarketOffer{
				Commodity: long, BuyPrice: figure, SellPrice: figure, Supply: figure, Demand: figure,
				Rare: true, HomeStation: true,
			},
			Category: long,
		})
	}
	for range search.MaxProhibitedCommodities {
		m.Station.ProhibitedCommodities = append(m.Station.ProhibitedCommodities, long)
	}
	player := &fakePlayer{cur: searchtools.CurrentSystem{Name: long, SeenAt: fixedNow}}
	cs, _ := connectWithPlayer(t, &fakeSearcher{market: m}, fixedNow, player.system)
	text, got := mcptest.Answer(t, callTool(t, cs, stationMarket, map[string]any{
		"station_name": long, "limit": search.MaxMarketEntries, "page": 999,
		"include_fleet_carriers": true, "include_settlements": true,
	}))
	if rows := rowsOf(t, got); len(rows) != search.MaxMarketEntries {
		t.Fatalf("answer has %d commodities, want %d", len(rows), search.MaxMarketEntries)
	}
	if list, _ := got["prohibited_commodities"].([]any); len(list) != search.MaxProhibitedCommodities {
		t.Fatalf("answer has %d prohibited goods, want %d", len(list), search.MaxProhibitedCommodities)
	}
	if got["next_page"] == nil || got["reference_is_player_location"] != true {
		t.Fatalf("the largest answer lacks next_page or the player's location: %v, %v", got["next_page"], got["reference_is_player_location"])
	}
	return text, got
}
