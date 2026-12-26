package searchtools_test

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of who may dock at a fleet carrier: the two
// properties of a row in the four station tools, the argument of the three
// searches with its counts, hint and paging, and every text of them. Every
// carrier here is made up.

// The texts, word for word, as a model reads them.
const (
	carrierAccessArgumentText = "Docking accesses, in the words of a row's carrier_docking_access; a fleet carrier must have one of them. " +
		"It narrows the fleet carriers alone, every other station stays, and it needs include_fleet_carriers true. " +
		"A carrier of unknown access is kept only when unknown is given. " +
		"The server leaves the other carriers out itself, after Spansh has answered, so a page can hold fewer rows than limit, or none, " +
		"and still have a next_page; stations_scanned and stations_dropped say how many stations the page looked at and left out."
	rowCarrierAccessText = "Given only for a fleet carrier: who may dock, as Spansh's record of the carrier gives it. " +
		"all, friends, squadron, squadron_friends and none are Spansh's own values All, Friends, Squadron, Squadron Friends and None. " +
		"unknown means that Spansh gives no value, or one this server does not know: it does not mean open. " +
		"Only the player knows whether a carrier open to friends or to a squadron lets them in, and its owner can change the access."
	rowCarrierRecordText = "Given only for a fleet carrier: when Spansh last updated its record of the carrier, " +
		"which carrier_docking_access is read from, in UTC (RFC 3339). " +
		"It is not the date of a market, shipyard or outfitting, and Spansh does not say when the access itself was reported."
	stationsScannedText = "Present only with carrier_docking_access: how many stations of Spansh's answer this page looked at."
	stationsDroppedText = "Present only with carrier_docking_access: how many of the stations this page looked at are fleet carriers " +
		"whose docking access was not asked for, and were left out."
	stationsTotalText = "How many stations matched the filters Spansh applied. " +
		"With carrier_docking_access it is counted before the server left any carrier out."
	stationsEmptyText = "Empty when nothing matched, or when carrier_docking_access left out every station of the page."

	searchesCarrierSentence = "A fleet carrier's row says who may dock in carrier_docking_access; unknown there does not mean open. " +
		"The argument of that name narrows the fleet carriers alone. "
	marketCarrierSentence = "For a fleet carrier, station says who may dock in carrier_docking_access; unknown there does not mean open. "
)

// carrierAccessRefusal is the refusal of a call that gives
// carrier_docking_access, first the value first, and leaves every fleet
// carrier out.
func carrierAccessRefusal(first string) string {
	return `The argument carrier_docking_access has the value "` + first + `", which narrows the fleet carriers alone, ` +
		"and this search leaves every fleet carrier out. " +
		"Set include_fleet_carriers to true, or leave carrier_docking_access out, and call again."
}

// carrierScanText is the hint of a page that looked at scanned stations and
// left dropped of them out; more says whether Spansh's answer goes on.
func carrierScanText(scanned, dropped int, more bool) string {
	hint := fmt.Sprintf("This page looked at %d stations of Spansh's answer and left out %d fleet carriers "+
		"whose docking access is not among those carrier_docking_access names. "+
		"total counts the stations before any was left out. ", scanned, dropped)
	if more {
		return hint + "The scan stopped at the end of this page and says nothing of the stations after it: ask for next_page to go on."
	}
	return hint + "The scan reached the end of Spansh's answer for this search."
}

// carrierSearch is a search that takes the argument, by the name its subtests
// have: the three tools', and the rare goods search of the second.
type carrierSearch struct {
	name string
	stationSearch
}

var carrierSearches = []carrierSearch{
	{findStations, stationSearches[0]},
	{findCommodityMarkets, stationSearches[1]},
	{"rare_goods", stationSearch{findCommodityMarkets, rareGoodsArgs, rareGoodsPage}},
	{findShipsAndModules, stationSearches[2]},
}

// withAccess returns the arguments of a call to s that includes fleet
// carriers and gives the argument the value accesses, with extra added.
func (s carrierSearch) withAccess(accesses []string, extra map[string]any) map[string]any {
	args := s.args(map[string]any{"include_fleet_carriers": true, "carrier_docking_access": accesses})
	maps.Copy(args, extra)
	return args
}

// answer calls s with args over a searcher that answers p.
func (s carrierSearch) answer(t *testing.T, p search.StationPage, args map[string]any) map[string]any {
	t.Helper()
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	_, got := mcptest.Answer(t, callTool(t, cs, s.tool, args))
	return got
}

// scanPage is a page of s as search.Service leaves it for a query with docking
// accesses: page of limit rows, of which Spansh returned scanned and the
// service left out dropped, and Spansh's total. The rows kept are fleet
// carriers of access all.
func (s carrierSearch) scanPage(total int, capped bool, page, limit, scanned, dropped int) search.StationPage {
	p := s.page()
	row := p.Stations[0]
	row.Class, row.Type, row.CarrierDockingAccess = search.ClassFleetCarrier, "Drake-Class Carrier", search.DockingAll
	p.Total, p.TotalIsCapped, p.Page, p.Limit = total, capped, page, limit
	p.CarrierScan = &search.AbsentScan{Scanned: scanned, Dropped: dropped}
	p.Stations = nil
	for i := range scanned - dropped {
		row.Name = fmt.Sprintf("Example Carrier %d", i+1)
		p.Stations = append(p.Stations, row)
	}
	return p
}

// scanAnswer asks s, for access all, for the page p's page and limit.
func (s carrierSearch) scanAnswer(t *testing.T, p search.StationPage) map[string]any {
	t.Helper()
	return s.answer(t, p, s.withAccess([]string{"all"}, map[string]any{"page": p.Page, "limit": p.Limit}))
}

// scanFieldsAre checks the answer's own fields named in want, nil for a field
// that must be absent, and that it lists rows stations.
func scanFieldsAre(t *testing.T, got, want map[string]any, rows int) {
	t.Helper()
	for key, w := range want {
		v, ok := got[key]
		switch {
		case w == nil && ok:
			t.Errorf("the answer gives %s %v, want it absent", key, v)
		case w != nil && !reflect.DeepEqual(v, w):
			t.Errorf("the answer gives %s %#v, want %#v", key, v, w)
		}
	}
	if list, ok := got["stations"].([]any); !ok || len(list) != rows {
		t.Errorf("stations = %v, want a list of %d", got["stations"], rows)
	}
}

// TestCarrierDockingAccessRows checks the two properties of a fleet carrier in
// the row all four station tools share, in a rare goods search too.
func TestCarrierDockingAccessRows(t *testing.T) {
	type rowTool struct {
		name string
		// show returns the station of an answer, as the tool shows a station
		// that change was made to.
		show func(t *testing.T, change func(*search.Station)) map[string]any
	}
	var tools []rowTool
	for _, s := range carrierSearches {
		tools = append(tools, rowTool{s.name, func(t *testing.T, change func(*search.Station)) map[string]any {
			t.Helper()
			p := s.page()
			change(&p.Stations[0])
			got := s.answer(t, p, s.args(map[string]any{"include_fleet_carriers": true}))
			row, _ := got["stations"].([]any)[0].(map[string]any)
			return row
		}})
	}
	tools = append(tools, rowTool{stationMarket, func(t *testing.T, change func(*search.Station)) map[string]any {
		t.Helper()
		m := exampleMarket()
		change(&m.Station)
		_, got := askMarket(t, m, map[string]any{"include_fleet_carriers": true})
		station, _ := got["station"].(map[string]any)
		return station
	}})

	// A time of the record that is no time of any other part of a row, in a
	// zone other than UTC.
	recordTime := time.Date(3311, 3, 10, 9, 30, 0, 0, time.FixedZone("CET", 3600))
	const recordTimeText = "3311-03-10T08:30:00Z"
	carrier := func(access search.CarrierDockingAccess) func(*search.Station) {
		return func(s *search.Station) {
			s.Name, s.Type, s.Class = "Example Carrier One", "Drake-Class Carrier", search.ClassFleetCarrier
			s.CarrierDockingAccess, s.UpdatedAt = access, recordTime
		}
	}
	for _, tool := range tools {
		t.Run(tool.name, func(t *testing.T) {
			t.Run("each_word", func(t *testing.T) {
				for given, want := range map[search.CarrierDockingAccess]string{
					search.DockingAll:             "all",
					search.DockingFriends:         "friends",
					search.DockingSquadron:        "squadron",
					search.DockingSquadronFriends: "squadron_friends",
					search.DockingNone:            "none",
					search.DockingUnknown:         "unknown",
					"":                            "unknown",
					"crew_only":                   "unknown",
				} {
					row := tool.show(t, carrier(given))
					if row["kind"] != "fleet_carrier" || row["carrier_docking_access"] != want {
						t.Errorf("a %v of access %q shows %v, want %q", row["kind"], given, row["carrier_docking_access"], want)
					}
				}
			})
			t.Run("the_records_date", func(t *testing.T) {
				row := tool.show(t, carrier(search.DockingAll))
				if row["carrier_record_updated_at"] != recordTimeText {
					t.Errorf("carrier_record_updated_at = %v, want %s", row["carrier_record_updated_at"], recordTimeText)
				}
				if at, ok := row["updated_at"]; ok != (tool.name == findStations) || ok && at != recordTimeText {
					t.Errorf("updated_at = %v; only a row of find_stations gives it, and it is the same time", at)
				}
				// No age stands beside it.
				for key := range row {
					if strings.HasPrefix(key, "carrier_") && key != "carrier_docking_access" && key != "carrier_record_updated_at" {
						t.Errorf("the row has another property of a carrier, %s", key)
					}
				}
				// With no time the date is absent, and the access stays.
				row = tool.show(t, func(s *search.Station) {
					carrier(search.DockingAll)(s)
					s.UpdatedAt = time.Time{}
				})
				if v, ok := row["carrier_record_updated_at"]; ok || row["carrier_docking_access"] != "all" {
					t.Errorf("with no time the row gives the date %v and the access %v, want none and all", v, row["carrier_docking_access"])
				}
			})
			t.Run("not_a_fleet_carrier", func(t *testing.T) {
				// Neither the words a carrier's row has nor an access a source
				// gives makes a station a fleet carrier.
				for _, c := range []struct {
					class search.StationClass
					kind  string
				}{
					{search.ClassStation, "Orbis Starport"},
					{search.ClassStation, "Mega ship"},
					{search.ClassSettlement, "Odyssey Settlement"},
				} {
					row := tool.show(t, func(s *search.Station) {
						s.Class, s.Type, s.UpdatedAt = c.class, c.kind, recordTime
						s.CarrierDockingAccess, s.ControllingFaction = search.DockingAll, "FleetCarrier"
					})
					if row["type"] != c.kind {
						t.Fatalf("the row's type is %v, want %s", row["type"], c.kind)
					}
					for _, key := range []string{"carrier_docking_access", "carrier_record_updated_at"} {
						if v, ok := row[key]; ok {
							t.Errorf("a %s gives %s %v, want it absent", c.kind, key, v)
						}
					}
				}
			})
		})
	}
}

// TestCarrierDockingAccessArgument checks the argument in the three searches,
// and in a rare goods search: the query, the refusal without fleet carriers,
// and the counts, hint and next_page of an answer.
func TestCarrierDockingAccessArgument(t *testing.T) {
	for _, s := range carrierSearches {
		t.Run(s.name, func(t *testing.T) {
			t.Run("query", func(t *testing.T) {
				ask := func(args map[string]any) search.StationQuery {
					fake := &fakeSearcher{page: s.page()}
					cs, _ := connect(t, fake, fixedNow)
					mcptest.Answer(t, callTool(t, cs, s.tool, args))
					return fake.lastQuery(t)
				}
				want := ask(s.args(map[string]any{"include_fleet_carriers": true}))
				if want.CarrierDockingAccesses != nil {
					t.Errorf("a call without the argument gives the query %v", want.CarrierDockingAccesses)
				}
				want.CarrierDockingAccesses = []search.CarrierDockingAccess{search.DockingSquadronFriends, search.DockingUnknown}
				if got := ask(s.withAccess([]string{"squadron_friends", "unknown"}, nil)); !reflect.DeepEqual(got, want) {
					t.Errorf("query = %+v\nwant    %+v", got, want)
				}
			})
			t.Run("refused_without_fleet_carriers", func(t *testing.T) {
				for name, args := range map[string]map[string]any{
					"left_out": s.args(map[string]any{"carrier_docking_access": []string{"all", "none"}}),
					"false":    s.args(map[string]any{"carrier_docking_access": []string{"all", "none"}, "include_fleet_carriers": false}),
				} {
					fake := &fakeSearcher{page: s.page()}
					cs, logs := connect(t, fake, fixedNow)
					if got, want := errorResultText(t, callTool(t, cs, s.tool, args)), carrierAccessRefusal("all"); got != want {
						t.Errorf("%s: refusal = %q\nwant      %q", name, got, want)
					}
					if asked := fake.startsOf(); len(asked) != 0 {
						t.Errorf("%s: the searcher was asked %v, want nothing", name, asked)
					}
					if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
						t.Errorf("%s: log lines = %v, want one at info level", name, recs)
					}
				}
				// An empty list is none, so it needs no carriers.
				s.answer(t, s.page(), s.args(map[string]any{"carrier_docking_access": []string{}}))
			})
			t.Run("counts_and_hint", func(t *testing.T) {
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(23, false, 0, 10, 10, 5)), map[string]any{
					"stations_scanned": 10.0, "stations_dropped": 5.0, "total": 23.0, "total_is_capped": false,
					"next_page": 1.0, "hint": carrierScanText(10, 5, true),
				}, 5)
				// A page that left nothing out shows a 0, and says as much.
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(23, false, 0, 10, 10, 0)), map[string]any{
					"stations_scanned": 10.0, "stations_dropped": 0.0, "next_page": 1.0, "hint": carrierScanText(10, 0, true),
				}, 10)
			})
			t.Run("whole_page_left_out", func(t *testing.T) {
				// No row, and still the page to ask for next, and no word of a
				// search that found nothing.
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(23, false, 0, 3, 3, 3)), map[string]any{
					"stations_scanned": 3.0, "stations_dropped": 3.0, "total": 23.0,
					"next_page": 1.0, "hint": carrierScanText(3, 3, true),
				}, 0)
				// Spansh stopped counting at the end of a full page: its answer
				// may go on.
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(3, true, 0, 3, 3, 3)), map[string]any{
					"total_is_capped": true, "next_page": 1.0, "hint": carrierScanText(3, 3, true),
				}, 0)
			})
			t.Run("last_page", func(t *testing.T) {
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(5, false, 1, 3, 2, 1)), map[string]any{
					"stations_scanned": 2.0, "stations_dropped": 1.0, "total": 5.0, "page": 1.0,
					"next_page": nil, "hint": carrierScanText(2, 1, false),
				}, 1)
				// Left out whole, too; and a capped total with a page that is
				// not full.
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(5, false, 1, 3, 2, 2)), map[string]any{
					"next_page": nil, "hint": carrierScanText(2, 2, false),
				}, 0)
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(3, true, 0, 3, 2, 0)), map[string]any{
					"next_page": nil, "hint": carrierScanText(2, 0, false),
				}, 2)
			})
			t.Run("nothing_looked_at", func(t *testing.T) {
				// Both counts are shown, and the hint is an empty answer's
				// own, which suggests nothing for the argument.
				got := s.scanAnswer(t, s.scanPage(0, false, 0, 3, 0, 0))
				scanFieldsAre(t, got, map[string]any{"stations_scanned": 0.0, "stations_dropped": 0.0, "total": 0.0, "next_page": nil}, 0)
				if hint, _ := got["hint"].(string); !strings.HasPrefix(hint, "No station matched this search from Sol.") || strings.Contains(hint, "docking_access") {
					t.Errorf("hint %q, want an empty answer's, which does not name carrier_docking_access", hint)
				}
				// A page past the end.
				scanFieldsAre(t, s.scanAnswer(t, s.scanPage(5, false, 7, 3, 0, 0)), map[string]any{
					"stations_scanned": 0.0, "stations_dropped": 0.0, "next_page": nil,
					"hint": "Page 7 is past the end: 5 stations matched, on pages 0 to 1. Ask for an earlier page.",
				}, 0)
			})
			t.Run("no_counts_without_it", func(t *testing.T) {
				// The service gives a page counts only for a query with the
				// list, and the tool reads them from the page: a page without
				// them shows neither and has the hint it always had.
				args := s.args(map[string]any{"include_fleet_carriers": true})
				p := s.scanPage(23, false, 0, 3, 3, 0)
				p.CarrierScan = nil
				none := map[string]any{"stations_scanned": nil, "stations_dropped": nil, "hint": nil, "next_page": 1.0}
				scanFieldsAre(t, s.answer(t, p, args), none, 3)

				p = s.scanPage(0, false, 0, 3, 0, 0)
				p.CarrierScan = nil
				got := s.answer(t, p, args)
				scanFieldsAre(t, got, map[string]any{"stations_scanned": nil, "stations_dropped": nil, "next_page": nil}, 0)
				if hint, _ := got["hint"].(string); !strings.HasPrefix(hint, "No station matched this search from Sol.") {
					t.Errorf("hint %q, want an empty answer's", hint)
				}
			})
		})
	}

	t.Run("station_market_refuses_it", func(t *testing.T) {
		fake := &fakeSearcher{market: exampleMarket()}
		cs, _ := connect(t, fake, fixedNow)
		if !refusedCall(t, cs, stationMarket, map[string]any{
			"station_name": "Example Station", "reference_system": "Example System",
			"include_fleet_carriers": true, "carrier_docking_access": []string{"all"},
		}) {
			t.Error("station_market accepts carrier_docking_access")
		}
		if asked := fake.startsOf(); len(asked) != 0 {
			t.Errorf("the searcher was asked %v, want nothing", asked)
		}
		tool := listedToolNamed(t, cs, stationMarket)
		if _, ok := viewOf(t, tool.InputSchema).Properties["carrier_docking_access"]; ok {
			t.Error("station_market's schema has carrier_docking_access")
		}
		for _, count := range []string{"stations_scanned", "stations_dropped"} {
			if _, ok := viewOf(t, tool.OutputSchema).Properties[count]; ok {
				t.Errorf("station_market's answer has %s", count)
			}
		}
	})
}

// TestCarrierDockingAccessTexts checks, word for word, every text on who may
// dock at a fleet carrier, in each tool that has it.
func TestCarrierDockingAccessTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)

	t.Run("argument", func(t *testing.T) {
		for _, s := range stationSearches {
			tool := listedToolNamed(t, cs, s.tool)
			if got, _ := propertyDescription(t, tool, "carrier_docking_access"); got != carrierAccessArgumentText {
				t.Errorf("%s: the text of carrier_docking_access is\n%q\nwant\n%q", s.tool, got, carrierAccessArgumentText)
			}
			p := viewOf(t, tool.InputSchema).Properties["carrier_docking_access"]
			want := []any{"all", "friends", "squadron", "squadron_friends", "none", "unknown"}
			if p.Items == nil || !slices.Equal(p.Items.Enum, want) || p.Default != nil {
				t.Errorf("%s: carrier_docking_access is %+v, want a list of %v with no default", s.tool, p, want)
			}
		}
	})

	t.Run("row", func(t *testing.T) {
		for tool, at := range map[string]string{
			findStations: "stations.", findCommodityMarkets: "stations.", findShipsAndModules: "stations.", stationMarket: "station.",
		} {
			texts := schemaTexts(t, listedToolNamed(t, cs, tool).OutputSchema)
			for prop, want := range map[string]string{
				"carrier_docking_access":    rowCarrierAccessText,
				"carrier_record_updated_at": rowCarrierRecordText,
			} {
				if got := texts[at+prop]; got != want {
					t.Errorf("%s: the text of %s is\n%q\nwant\n%q", tool, at+prop, got, want)
				}
			}
		}
		// The text names each of the six words, as they are written.
		for _, a := range search.AllCarrierDockingAccesses() {
			if !strings.Contains(rowCarrierAccessText, string(a)) {
				t.Errorf("the row's text does not name %s", a)
			}
		}
	})

	t.Run("counts", func(t *testing.T) {
		for _, s := range stationSearches {
			schema := listedToolNamed(t, cs, s.tool).OutputSchema
			texts := schemaTexts(t, schema)
			for prop, want := range map[string]string{"stations_scanned": stationsScannedText, "stations_dropped": stationsDroppedText} {
				if texts[prop] != want {
					t.Errorf("%s: the text of %s is\n%q\nwant\n%q", s.tool, prop, texts[prop], want)
				}
				if slices.Contains(viewOf(t, schema).Required, prop) {
					t.Errorf("%s requires %s, which an answer without the argument lacks", s.tool, prop)
				}
			}
		}
	})

	t.Run("total_and_stations", func(t *testing.T) {
		for tool, found := range map[string]string{
			findStations:         "The stations found, nearest first. ",
			findCommodityMarkets: "The stations found, in the order asked for. ",
			findShipsAndModules:  "The stations found, nearest first. ",
		} {
			texts := schemaTexts(t, listedToolNamed(t, cs, tool).OutputSchema)
			for prop, want := range map[string]string{"total": stationsTotalText, "stations": found + stationsEmptyText} {
				if texts[prop] != want {
					t.Errorf("%s: the text of %s is\n%q\nwant\n%q", tool, prop, texts[prop], want)
				}
			}
		}
	})

	t.Run("descriptions", func(t *testing.T) {
		// Each sentence stands once, directly after the one that says fleet
		// carriers are left out unless the switch is on.
		for tool, want := range map[string]string{
			findStations:         "unless include_fleet_carriers or include_settlements is true. " + searchesCarrierSentence,
			findCommodityMarkets: "unless include_fleet_carriers or include_settlements is true; carrier prices and stock change quickly, and carriers move. " + searchesCarrierSentence,
			findShipsAndModules:  "unless include_fleet_carriers is true, and carriers move; Odyssey on-foot settlements are not searched. " + searchesCarrierSentence,
			stationMarket:        "unless include_fleet_carriers or include_settlements is true. " + marketCarrierSentence,
		} {
			d := listedToolNamed(t, cs, tool).Description
			if strings.Count(d, want) != 1 || strings.Count(d, "carrier_docking_access") != 1 {
				t.Errorf("%s's description does not hold, once and alone, %q: %q", tool, want, d)
			}
			if len(d) >= 4000 {
				t.Errorf("%s's description is %d bytes, want under 4000", tool, len(d))
			}
			for _, r := range d {
				if r > 127 {
					t.Errorf("%s's description holds %q, which is not ASCII", tool, r)
				}
			}
		}
	})
}

// widestDockingAccess returns the docking access whose word is the longest, as
// an answer writes it.
func widestDockingAccess() search.CarrierDockingAccess {
	var widest search.CarrierDockingAccess
	for _, a := range search.AllCarrierDockingAccesses() {
		if len(a) > len(widest) {
			widest = a
		}
	}
	return widest
}

// fullScan is the counts of a full page from which no carrier was left out:
// the only page with the argument that has the most rows.
func fullScan() *search.AbsentScan {
	return &search.AbsentScan{Scanned: search.MaxLimit}
}

// TestLargestAnswersHoldCarrierDockingAccess checks that the answers
// TestLargestAnswerFitsBudget measures hold a fleet carrier's two properties
// on every row, the access at its widest, and, for the searches, the counts
// and the hint of a call with the argument.
func TestLargestAnswersHoldCarrierDockingAccess(t *testing.T) {
	holds := func(t *testing.T, station any) {
		t.Helper()
		row, _ := station.(map[string]any)
		if row["carrier_docking_access"] != "squadron_friends" {
			t.Errorf("carrier_docking_access = %v, want the widest, squadron_friends", row["carrier_docking_access"])
		}
		if want := fixedNow.Add(-99999 * time.Hour).Format(time.RFC3339); row["carrier_record_updated_at"] != want {
			t.Errorf("carrier_record_updated_at = %v, want %s", row["carrier_record_updated_at"], want)
		}
	}
	for name, largest := range map[string]func(*testing.T) (string, map[string]any){
		findStations:         largestStationsAnswer,
		findCommodityMarkets: largestMarketAnswer,
		"rare_goods":         largestRareGoodsAnswer,
		findShipsAndModules:  largestShipsAnswer,
	} {
		t.Run(name, func(t *testing.T) {
			_, got := largest(t)
			scanFieldsAre(t, got, map[string]any{
				"stations_scanned": float64(search.MaxLimit), "stations_dropped": 0.0,
				"hint": carrierScanText(search.MaxLimit, 0, true),
			}, search.MaxLimit)
			for _, row := range got["stations"].([]any) {
				holds(t, row)
			}
		})
	}
	t.Run(stationMarket, func(t *testing.T) {
		_, got := largestStationMarketAnswer(t)
		holds(t, got["station"])
	})
}
