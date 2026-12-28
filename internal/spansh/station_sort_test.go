package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// stationOrderBy is an order of a station search with no name.
func stationOrderBy(by search.StationSort, d search.SortDirection) search.SortOrder[search.StationSort] {
	return search.SortOrder[search.StationSort]{By: by, Direction: d}
}

// shareOf is the order by a station's share of an economy.
func shareOf(economy string, d search.SortDirection) search.SortOrder[search.StationSort] {
	return search.SortOrder[search.StationSort]{By: search.StationSortEconomyShare, Direction: d, Name: economy}
}

// buying and selling are a market part for commodity.
func buying(commodity string) *search.MarketFilter {
	return &search.MarketFilter{Commodity: commodity, Side: search.SideBuy}
}

func selling(commodity string) *search.MarketFilter {
	return &search.MarketFilter{Commodity: commodity, Side: search.SideSell}
}

// measuredStationSorts is each order of a station search but distance and the
// two of a commodity, beside the field of Spansh's it was measured to sort by,
// written out here apart from the adapter's own mapping.
var measuredStationSorts = map[search.StationSort]string{
	"arrival_ls": "distance_to_arrival", "body_gravity_g": "body_gravity",
	"controlling_faction_influence_percent": "controlling_minor_faction_influence", "economy_share": "economies",
	"large_pads": "large_pads", "medium_pads": "medium_pads", "small_pads": "small_pads", "system_population": "system_population",
	"visits_6h": "visits_6h", "visits_12h": "visits_12h", "visits_24h": "visits_24h", "visits_7d": "visits_7d",
	"visits_30d": "visits_30d", "visits_all_time": "visits_all_time", "trending_24h": "trending_24h",

	"updated_at": "updated_at", "market_updated_at": "market_updated_at", "shipyard_updated_at": "shipyard_updated_at",
	"outfitting_updated_at": "outfitting_updated_at",

	"system_powers": "system_power",

	"name": "name", "real_name": "real_name", "carrier_name": "carrier_name", "carrier_docking_access": "carrier_docking_access",
	"type": "type", "station_state": "state", "allegiance": "allegiance", "government": "government",
	"controlling_faction": "controlling_minor_faction", "controlling_faction_state": "controlling_minor_faction_state",
	"material_trader": "material_trader", "technology_broker": "technology_broker", "primary_economy": "primary_economy",
	"secondary_economy": "secondary_economy", "body_type": "body_type", "body_subtype": "body_subtype", "system": "system_name",
	"system_controlling_power": "system_controlling_power", "system_power_state": "system_power_state",
	"system_primary_economy": "system_primary_economy", "system_secondary_economy": "system_secondary_economy",
	"system_region": "system_region",
}

// sortedStationCase is one recorded station search by an order, or a direction
// of one, that the older sets do not hold. Its golden body and answer are
// requests/stations/<golden>.json and responses/stations/<golden>.json. The live
// tests ask the same again.
type sortedStationCase struct {
	golden string // the subtest's name too
	// sentAt is when it was sent to Spansh, as the manifest's note gives it, and
	// the clock its replay runs on.
	sentAt time.Time
	query  search.StationQuery
	// want is what each row was sorted by; none for the search by price, whose
	// prices are prices.
	want   []search.SortValue
	prices []int
}

// stationsFromSol is a search within maxLY of Sol in an order, with a page of 3.
func stationsFromSol(maxLY float64, order search.SortOrder[search.StationSort], m *search.MarketFilter, visits ...search.VisitLimit) search.StationQuery {
	return search.StationQuery{ReferenceSystem: "Sol", MaxDistanceLY: maxLY, Limit: 3, Sort: order, Market: m, Visits: visits}
}

// sortedSentAt is the given time of 2026-12-27, UTC.
func sortedSentAt(hour, min, sec int) time.Time {
	return time.Date(2026, 12, 27, hour, min, sec, 0, time.UTC)
}

// numbers and words are sort values.
func numbers(vs ...float64) []search.SortValue {
	var out []search.SortValue
	for _, v := range vs {
		out = append(out, search.SortNumber(v))
	}
	return out
}

func words(vs ...string) []search.SortValue {
	var out []search.SortValue
	for _, v := range vs {
		out = append(out, search.SortWord(v))
	}
	return out
}

// busyStations is the query of sorted_by_visits, whose rows hold all seven
// figures.
func busyStations() search.StationQuery {
	return stationsFromSol(50, stationOrderBy(search.StationSortVisits6h, search.SortDescending), nil,
		search.VisitLimit{Figure: search.FigureVisits6h, Min: ptr(5.0)},
		search.VisitLimit{Figure: search.FigureTrending24h, Max: ptr(5.0)})
}

// busyStationsSentAt is when it was sent.
var busyStationsSentAt = sortedSentAt(14, 51, 52)

// sortedStationCases are the recorded searches: by a visit figure with two
// limits, by a share of an economy, by a commodity's supply and by its demand,
// by price in the direction that is not its own, by another number, by a time,
// by a word few stations have and by a list.
var sortedStationCases = []sortedStationCase{
	{golden: "sorted_by_visits", sentAt: busyStationsSentAt, query: busyStations(), want: numbers(24, 17, 16)},
	{golden: "sorted_by_economy_share", sentAt: sortedSentAt(14, 51, 58),
		query: stationsFromSol(40, shareOf("refinery", search.SortDescending), nil), want: numbers(260, 255, 255)},
	{golden: "sorted_by_supply", sentAt: sortedSentAt(14, 52, 4),
		query: stationsFromSol(100, stationOrderBy(search.SortQuantity, search.SortDescending), buying("Tritium"),
			search.VisitLimit{Figure: search.FigureVisits7d, Min: ptr(1.0)}), want: numbers(1248420, 1219328, 994373)},
	{golden: "sorted_by_demand", sentAt: sortedSentAt(14, 52, 10),
		query: stationsFromSol(40, stationOrderBy(search.SortQuantity, search.SortDescending), selling("Gold")), want: numbers(13987138, 2103127, 1376686)},
	{golden: "dearest_tritium", sentAt: sortedSentAt(14, 52, 15),
		query: stationsFromSol(100, stationOrderBy(search.SortPrice, search.SortDescending), buying("Tritium")), prices: []int{57836, 57742, 57662}},
	{golden: "sorted_by_body_gravity", sentAt: sortedSentAt(14, 52, 21),
		query: stationsFromSol(20, stationOrderBy(search.StationSortBodyGravity, search.SortDescending), nil),
		want:  numbers(2.75635036198634, 2.10081350056082, 1.94679055776486)},
	{golden: "sorted_by_shipyard_updated_at", sentAt: sortedSentAt(14, 52, 27),
		query: stationsFromSol(30, stationOrderBy(search.StationSortShipyardUpdatedAt, search.SortAscending), nil),
		want: []search.SortValue{
			search.SortTime(time.Date(2021, 5, 20, 8, 40, 19, 0, time.UTC)), search.SortTime(time.Date(2021, 5, 21, 23, 28, 27, 0, time.UTC)),
			search.SortTime(time.Date(2021, 5, 26, 10, 36, 16, 0, time.UTC)),
		}},
	{golden: "sorted_by_real_name", sentAt: sortedSentAt(14, 52, 32),
		query: stationsFromSol(100, stationOrderBy(search.StationSortRealName, search.SortAscending), nil),
		want:  words("Example Anchorage", "Example Bastion", "Example Citadel")},
	{golden: "sorted_by_system_powers", sentAt: sortedSentAt(14, 53, 36),
		query: stationsFromSol(100, stationOrderBy(search.StationSortSystemPowers, search.SortDescending),
			&search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy, MinQuantity: 950000},
			search.VisitLimit{Figure: search.FigureVisits7d, Min: ptr(1.0)}), want: words("Yuri Grom", "Edmund Mahon", "Edmund Mahon")},
}

// answering is a replay on the clock now with one search answered as given: the
// request req, and no other body, sent to path gets answer.
func answering(t *testing.T, path string, req any, answer []byte, now func() time.Time) replay {
	t.Helper()
	const golden, given = "requests/made.json", "responses/made.json"
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	set := overlayFS{os.DirFS(replayDir), fstest.MapFS{golden: {Data: body}, given: {Data: answer}}}
	srv := spanshtest.New(t, set, spanshtest.Options{})
	srv.Handle(spanshtest.Route{Method: "POST", Path: path, Body: golden, Answers: []spanshtest.Answer{{File: given}}})
	client := New(upstream.New(upstream.Options{UserAgent: "elite-mcp-test", Clock: instantClock{}}), srv.URL()+"/")
	if now == nil {
		now = srv.RecordedAt
	}
	return replay{srv: srv, client: client, svc: search.NewService(client, now)}
}

// stationsAnswering is answering for the station search q.
func stationsAnswering(t *testing.T, q search.StationQuery, now time.Time, answer []byte) replay {
	t.Helper()
	req, _, err := seededClient(t).stationSearch(context.Background(), serviced(t, q, now))
	if err != nil {
		t.Fatal(err)
	}
	return answering(t, stationSearchPath, req, answer, func() time.Time { return now })
}

// decodedStations returns what the adapter makes of answer for the query q,
// before the domain checks it.
func decodedStations(t *testing.T, q search.StationQuery, answer []byte) ([]search.Station, error) {
	t.Helper()
	q.ReferenceSystem = "Sol"
	page, err := stationsAnswering(t, q, builderNow, answer).client.Stations(context.Background(), serviced(t, q, builderNow))
	if err != nil && len(page.Stations) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stations))
	}
	return page.Stations, err
}

// oneRow is an answer of the one row.
func oneRow(row string) []byte { return []byte(`{"count":1,"results":[` + row + `]}`) }

// editedRows returns the recorded station answer <name> with its rows changed.
func editedRows(t *testing.T, name string, edit func(rows []map[string]any) []map[string]any) []byte {
	t.Helper()
	var answer map[string]any
	if err := json.Unmarshal(readFile(t, "responses/stations/"+name+".json"), &answer); err != nil {
		t.Fatal(err)
	}
	var rows []map[string]any
	for _, r := range answer["results"].([]any) {
		rows = append(rows, r.(map[string]any))
	}
	answer["results"] = edit(rows)
	data, err := json.Marshal(answer)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// recordedRow returns the first row of the recorded station answers that has
// the key field, and what it holds there.
func recordedRow(t *testing.T, field string) (row string, value any) {
	t.Helper()
	for _, s := range seeds(t, replayDir, kindStations) {
		var answer struct {
			Results []json.RawMessage `json:"results"`
		}
		if err := json.Unmarshal(s.data, &answer); err != nil {
			t.Fatal(err)
		}
		for _, raw := range answer.Results {
			var keys map[string]any
			if err := json.Unmarshal(raw, &keys); err != nil {
				t.Fatal(err)
			}
			if v := keys[field]; v != nil && v != "" {
				return string(raw), v
			}
		}
	}
	t.Fatalf("no recorded station row has %q", field)
	return "", nil
}

// TestStationSortValues checks, for every order but distance and price, that
// its field is in Spansh's recorded list and that each row gives the value of
// the very key Spansh sorted by, against the row's JSON read apart from the
// adapter.
func TestStationSortValues(t *testing.T) {
	listed := recordedSortableFields(t, sortableStations)
	if len(listed) != 55 {
		t.Errorf("the recorded list holds %d fields, want the 55 recorded", len(listed))
	}
	orders := search.StationSortsFor(false)[1:]
	if len(orders) != 42 || len(measuredStationSorts) != len(orders) {
		t.Errorf("the domain has %d orders beside distance and those of a commodity, and %d fields were measured; want 42 of each",
			len(orders), len(measuredStationSorts))
	}
	inList := func(t *testing.T, field string) {
		t.Helper()
		if !slices.Contains(listed, field) {
			t.Errorf("Spansh's list does not hold %q", field)
		}
	}
	valueOf := func(t *testing.T, order search.SortOrder[search.StationSort], m *search.MarketFilter, row string) search.SortValue {
		t.Helper()
		rows, err := decodedStations(t, search.StationQuery{Sort: order, Market: m}, oneRow(row))
		if err != nil {
			t.Fatal(err)
		}
		if len(rows) != 1 {
			t.Fatalf("%d rows, want 1", len(rows))
		}
		return rows[0].SortValue
	}
	for _, by := range orders {
		t.Run(string(by), func(t *testing.T) {
			field := measuredStationSorts[by]
			inList(t, field)
			var row string
			var held any
			if by == search.StationSortCarrierName {
				// No fleet carrier's name of a player's is recorded.
				row, held = `{"name":"X0X-X0X","type":"Drake-Class Carrier","carrier_name":"EXAMPLE CARRIER"}`, "EXAMPLE CARRIER"
			} else {
				row, held = recordedRow(t, field)
			}
			for _, d := range search.AllSortDirections() {
				order := stationOrderBy(by, d)
				var want search.SortValue
				switch v := held.(type) {
				case float64:
					if by == search.StationSortControllingFactionInfluence {
						v *= 100
					}
					want = search.SortNumber(v)
				case string:
					want = search.SortWord(v)
					if strings.HasSuffix(field, "updated_at") {
						at, err := time.Parse(time.RFC3339, v)
						if err != nil {
							t.Fatal(err)
						}
						want = search.SortTime(at)
					}
				case []any:
					if by == search.StationSortEconomyShare {
						// The last entry, so that reading the first would show.
						entry := v[len(v)-1].(map[string]any)
						order.Name = entry["name"].(string)
						want = search.SortNumber(entry["share"].(float64))
						break
					}
					var powers []string
					for _, p := range v {
						powers = append(powers, p.(string))
					}
					slices.Sort(powers)
					want = search.SortWord(powers[0])
					if d == search.SortDescending {
						want = search.SortWord(powers[len(powers)-1])
					}
				}
				if got := valueOf(t, order, nil, row); want.IsNone() || got != want {
					t.Errorf("%s: %s, want %s, and a value", d, got, want)
				}
			}
		})
	}
	t.Run("quantity", func(t *testing.T) {
		for _, c := range []struct {
			answer, field, key string
			market             *search.MarketFilter
		}{
			{"sorted_by_supply", "market_supply", "supply", buying("Tritium")},
			{"sorted_by_demand", "market_demand", "demand", selling("Gold")},
		} {
			inList(t, c.field)
			var answer struct {
				Results []json.RawMessage `json:"results"`
			}
			if err := json.Unmarshal(readFile(t, "responses/stations/"+c.answer+".json"), &answer); err != nil {
				t.Fatal(err)
			}
			var row struct {
				Market []map[string]any `json:"market"`
			}
			if err := json.Unmarshal(answer.Results[0], &row); err != nil {
				t.Fatal(err)
			}
			i := slices.IndexFunc(row.Market, func(e map[string]any) bool { return e["commodity"] == c.market.Commodity })
			if i <= 0 {
				t.Fatalf("%s stands at %d in the row's market; want it after another good", c.market.Commodity, i)
			}
			want := search.SortNumber(row.Market[i][c.key].(float64))
			if got := valueOf(t, stationOrderBy(search.SortQuantity, search.SortDescending), c.market, string(answer.Results[0])); got != want {
				t.Errorf("by %s: %s, want %s", c.field, got, want)
			}
		}
	})
	for _, c := range []struct {
		name   string
		by     search.StationSort
		market *search.MarketFilter
	}{
		{"distance_reads_none", search.SortDistance, nil},
		{"price_reads_none", search.SortPrice, buying("Tritium")},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := valueOf(t, stationOrderBy(c.by, search.SortDescending), c.market,
				`{"distance":4,"market":[{"commodity":"Tritium","buy_price":5,"supply":6}]}`)
			if !got.IsNone() {
				t.Errorf("value = %s, want none", got)
			}
		})
	}
}

// TestStationSortKeys checks the sort of the request for every order in both
// directions, and its shape where a name, a commodity or no second key makes it
// another.
func TestStationSortKeys(t *testing.T) {
	const second = `,{"distance":{"direction":"asc"}}]`
	for _, by := range search.StationSortsFor(false)[1:] {
		t.Run(string(by), func(t *testing.T) {
			for d, word := range map[search.SortDirection]string{search.SortAscending: "asc", search.SortDescending: "desc"} {
				order, key := stationOrderBy(by, d), `{"direction":"`+word+`"}`
				if by.NameVocabulary() != "" {
					order.Name, key = "high_tech", `[{"name":"High Tech","direction":"`+word+`"}]`
				}
				b := build(t, search.StationQuery{ReferenceSystem: "Sol", Sort: order})
				sameJSON(t, b.Sort, `[{"`+measuredStationSorts[by]+`":`+key+`}`+second)
				b.onlyFilters(t, "type")
			}
		})
	}
	for _, c := range []struct {
		name   string
		order  search.SortOrder[search.StationSort]
		market *search.MarketFilter
		want   string
	}{
		{"visits_6h_descending", stationOrderBy(search.StationSortVisits6h, search.SortDescending), nil,
			`[{"visits_6h":{"direction":"desc"}},{"distance":{"direction":"asc"}}]`},
		{"economy_share_ascending", shareOf("Refinery", search.SortAscending), nil,
			`[{"economies":[{"name":"Refinery","direction":"asc"}]},{"distance":{"direction":"asc"}}]`},
		{"quantity_buying", stationOrderBy(search.SortQuantity, search.SortDescending), buying("Tritium"),
			`[{"market_supply":[{"name":"Tritium","direction":"desc"}]},{"distance":{"direction":"asc"}}]`},
		{"quantity_selling", stationOrderBy(search.SortQuantity, search.SortDescending), selling("Tritium"),
			`[{"market_demand":[{"name":"Tritium","direction":"desc"}]},{"distance":{"direction":"asc"}}]`},
		{"price_buying_descending", stationOrderBy(search.SortPrice, search.SortDescending), buying("Tritium"),
			`[{"market_buy_price":[{"name":"Tritium","direction":"desc"}]}]`},
		{"price_selling_ascending", stationOrderBy(search.SortPrice, search.SortAscending), selling("Tritium"),
			`[{"market_sell_price":[{"name":"Tritium","direction":"asc"}]}]`},
		{"distance_descending", stationOrderBy(search.SortDistance, search.SortDescending), nil, `[{"distance":{"direction":"desc"}}]`},
		{"a_direction_alone", stationOrderBy("", search.SortDescending), nil, `[{"distance":{"direction":"desc"}}]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			sameJSON(t, build(t, search.StationQuery{ReferenceSystem: "Sol", Sort: c.order, Market: c.market}).Sort, c.want)
		})
	}

	// A query search.Service did not prepare is the caller's bug.
	market := func(order search.SortOrder[search.StationSort]) search.StationQuery {
		q := serviced(t, search.StationQuery{ReferenceSystem: "Sol", Market: buying("Tritium")}, builderNow)
		q.Sort = order
		return q
	}
	plain := func(order search.SortOrder[search.StationSort]) search.StationQuery {
		q := serviced(t, search.StationQuery{ReferenceSystem: "Sol"}, builderNow)
		q.Sort = order
		return q
	}
	badFigure := plain(nearestStations)
	badFigure.Visits = []search.VisitLimit{{Figure: "visits_1h", Min: ptr(1.0)}}
	for name, q := range map[string]search.StationQuery{
		"unmapped_order":            plain(stationOrderBy("colour", search.SortAscending)),
		"quantity_with_no_market":   plain(stationOrderBy(search.SortQuantity, search.SortAscending)),
		"no_direction":              plain(stationOrderBy(search.StationSortVisits6h, "")),
		"price_with_no_direction":   market(stationOrderBy(search.SortPrice, "")),
		"an_economy_not_resolved":   plain(shareOf("refinery", search.SortAscending)),
		"no_economy":                plain(shareOf("", search.SortAscending)),
		"an_unmapped_visit_figure":  badFigure,
		"an_order_no_market_offers": market(stationOrderBy("colour", search.SortAscending)),
	} {
		t.Run(name, func(t *testing.T) {
			if _, _, err := seededClient(t).stationSearch(context.Background(), q); err == nil || isContract(err) {
				t.Errorf("error = %v, want one that is no contract error", err)
			}
		})
	}
}

// TestVisitFilters checks that a limit on each visit figure is a range under
// Spansh's own name, with an open end filled in, and that nothing is written
// for a figure that is not limited.
func TestVisitFilters(t *testing.T) {
	for _, c := range []struct {
		name  string
		limit search.VisitLimit
		want  string
	}{
		{"both_ends", search.VisitLimit{Min: ptr(5.0), Max: ptr(20.0)}, `[5,20]`},
		{"a_least_alone", search.VisitLimit{Min: ptr(5.0)}, `[5,999999999]`},
		{"a_most_alone", search.VisitLimit{Max: ptr(20.0)}, `[0,20]`},
		{"a_most_of_0", search.VisitLimit{Max: ptr(0.0)}, `[0,0]`},
	} {
		t.Run(c.name, func(t *testing.T) {
			c.limit.Figure = search.FigureVisits6h
			b := build(t, search.StationQuery{ReferenceSystem: "Sol", Visits: []search.VisitLimit{c.limit}})
			sameJSON(t, b.filter(t, "visits_6h"), `{"comparison":"<=>","value":`+c.want+`}`)
			b.onlyFilters(t, "type", "visits_6h")
		})
	}
	for _, figure := range search.AllVisitFigures() {
		t.Run(string(figure), func(t *testing.T) {
			// A figure's name is Spansh's.
			b := build(t, search.StationQuery{ReferenceSystem: "Sol", Visits: []search.VisitLimit{{Figure: figure, Max: ptr(7.0)}}})
			sameJSON(t, b.filter(t, string(figure)), `{"comparison":"<=>","value":[0,7]}`)
			b.onlyFilters(t, "type", string(figure))
		})
	}
	t.Run("a_fraction_of_trending", func(t *testing.T) {
		b := build(t, search.StationQuery{ReferenceSystem: "Sol", Visits: []search.VisitLimit{
			{Figure: search.FigureTrending24h, Min: ptr(1.5)}, {Figure: search.FigureVisits7d, Min: ptr(3.0)}}})
		sameJSON(t, b.filter(t, "trending_24h"), `{"comparison":"<=>","value":[1.5,999999999]}`)
		sameJSON(t, b.filter(t, "visits_7d"), `{"comparison":"<=>","value":[3,999999999]}`)
		b.onlyFilters(t, "type", "trending_24h", "visits_7d")
	})
	for name, q := range map[string]search.StationQuery{
		"beside_a_commodity": {Market: buying("Tritium")},
		"beside_rare_goods":  {HomeRareGoods: true},
		"beside_a_ship":      {Ships: []string{"Anaconda"}},
		"beside_a_module":    {Modules: []search.ModuleFilter{fsd5A()}},
	} {
		t.Run(name, func(t *testing.T) {
			q.ReferenceSystem, q.Visits = "Sol", []search.VisitLimit{{Figure: search.FigureVisits30d, Max: ptr(20.0)}}
			sameJSON(t, build(t, q).filter(t, "visits_30d"), `{"comparison":"<=>","value":[0,20]}`)
		})
	}
}

// TestStationSortableFieldsList checks when Spansh's list of the stations'
// sortable fields is asked for, and that a field it lacks is never sent.
func TestStationSortableFieldsList(t *testing.T) {
	ctx := context.Background()
	dearest := sortedStationCases[4]
	if dearest.golden != "dearest_tritium" {
		t.Fatalf("the fifth case is %s, want the search by price", dearest.golden)
	}
	byDistance := repairQuery()
	byDistance.Sort = nearestStations
	unasked := map[string]search.StationQuery{"price": dearest.query, "distance": byDistance, "no_order": repairQuery()}

	wantSent := func(t *testing.T, r replay, lists, searches int) {
		t.Helper()
		if l, s := r.srv.RequestsTo(sortableStations.path), r.srv.RequestsTo(stationSearchPath); l != lists || s != searches {
			t.Errorf("%d requests for the list and %d searches, want %d and %d", l, s, lists, searches)
		}
	}
	// without holds the recorded list less visits_6h as if Spansh had sent it.
	without := func(t *testing.T) replay {
		r := newReplayAt(t, dearest.sentAt)
		fields := recordedSortableFields(t, sortableStations)
		left := slices.DeleteFunc(slices.Clone(fields), func(f string) bool { return f == "visits_6h" })
		if len(left) != len(fields)-1 {
			t.Fatalf("%d of %d fields left, want one gone", len(left), len(fields))
		}
		if _, err := r.client.sortables.get(ctx, sortableStations.path, func(context.Context) ([]string, error) { return left, nil }); err != nil {
			t.Fatal(err)
		}
		return r
	}

	t.Run("a_field_the_list_lacks", func(t *testing.T) {
		r := without(t)
		page, err := r.svc.Stations(ctx, busyStations())
		var gone *search.SourceOrderMissingError
		if !errors.As(err, &gone) {
			t.Fatalf("error = %v (%T), want a *search.SourceOrderMissingError", err, err)
		}
		if gone.Order != "visits_6h" || gone.Field != "visits_6h" || gone.List != "stations sortable_fields" || gone.Source != sourceName {
			t.Errorf("error = %+v, want the order, its field and the list", *gone)
		}
		wantDetail(t, asContract(t, err), `"visits_6h" is not in Spansh's stations sortable_fields list`)
		if len(page.Stations) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Stations))
		}
		wantSent(t, r, 0, 0)
	})
	t.Run("an_order_whose_field_has_another_name", func(t *testing.T) {
		r := newReplay(t)
		if _, err := r.client.sortables.get(ctx, sortableStations.path, func(context.Context) ([]string, error) { return []string{"distance"}, nil }); err != nil {
			t.Fatal(err)
		}
		_, err := r.svc.Stations(ctx, stationsFromSol(20, stationOrderBy(search.StationSortState, search.SortAscending), nil))
		var gone *search.SourceOrderMissingError
		if !errors.As(err, &gone) || gone.Order != "station_state" || gone.Field != "state" {
			t.Errorf("error = %v, want one that names station_state and state", err)
		}
		wantSent(t, r, 0, 0)
	})
	for name, q := range unasked {
		t.Run("the_list_lacks_a_field_and_the_order_is_"+name, func(t *testing.T) {
			r := without(t)
			page, err := r.svc.Stations(ctx, q)
			if err != nil || len(page.Stations) != 3 {
				t.Errorf("%d rows, %v; want 3", len(page.Stations), err)
			}
			wantSent(t, r, 0, 1)
		})
		t.Run("not_asked_for_by_"+name, func(t *testing.T) {
			r := newReplayAt(t, dearest.sentAt)
			page, err := r.svc.Stations(ctx, q)
			if err != nil || len(page.Stations) != 3 {
				t.Errorf("%d rows, %v; want 3", len(page.Stations), err)
			}
			for _, s := range page.Stations {
				if !s.SortValue.IsNone() {
					t.Errorf("%s has the sort value %s, want none", s.Name, s.SortValue)
				}
			}
			wantSent(t, r, 0, 1)
			if n := r.srv.RequestsTo(sortableSystems.path); n != 0 {
				t.Errorf("%d requests for the systems' list, want none", n)
			}
		})
	}
	t.Run("asked_for_once", func(t *testing.T) {
		r := newReplayAt(t, busyStationsSentAt)
		for range 2 {
			if _, err := r.svc.Stations(ctx, busyStations()); err != nil {
				t.Fatal(err)
			}
		}
		wantSent(t, r, 1, 2)
	})
	t.Run("not_asked_for_by_station_market", func(t *testing.T) {
		r := newReplay(t)
		if _, err := r.svc.StationMarket(ctx, stationMarketCases[0].query); err != nil {
			t.Fatal(err)
		}
		wantSent(t, r, 0, 1)
	})
}

// TestAbsentStationSortValues checks what is and is not a value of a row, by
// each kind of value.
func TestAbsentStationSortValues(t *testing.T) {
	none := search.SortValue{}
	power := stationOrderBy(search.StationSortSystemPowers, search.SortAscending)
	visits := stationOrderBy(search.StationSortVisits6h, search.SortDescending)
	updated := stationOrderBy(search.StationSortMarketUpdatedAt, search.SortDescending)
	government := stationOrderBy(search.StationSortGovernment, search.SortAscending)
	refinery := shareOf("Refinery", search.SortDescending)
	stock := stationOrderBy(search.SortQuantity, search.SortDescending)
	for _, c := range []struct {
		name  string
		order search.SortOrder[search.StationSort]
		row   string
		want  search.SortValue
	}{
		{"number/missing", visits, `{"name":"A"}`, none},
		{"number/null", visits, `{"visits_6h":null}`, none},
		{"number/zero", visits, `{"visits_6h":0}`, search.SortNumber(0)},
		{"time/missing", updated, `{"name":"A"}`, none},
		{"time/null", updated, `{"market_updated_at":null}`, none},
		{"word/missing", government, `{"name":"A"}`, none},
		{"word/null", government, `{"government":null}`, none},
		{"word/empty", government, `{"government":""}`, none},
		{"word/spanshs_own", government, `{"government":"Anarchy"}`, search.SortWord("Anarchy")},
		{"list/missing", power, `{"name":"A"}`, none},
		{"list/null", power, `{"system_power":null}`, none},
		{"list/empty", power, `{"system_power":[]}`, none},
		{"economy/missing", refinery, `{"name":"A"}`, none},
		{"economy/null", refinery, `{"economies":null}`, none},
		{"economy/empty", refinery, `{"economies":[]}`, none},
		{"economy/another_alone", refinery, `{"economies":[{"name":"Colony","share":100}]}`, none},
		{"economy/no_name", refinery, `{"economies":[{"share":100},{"name":null,"share":100}]}`, none},
		{"economy/no_share", refinery, `{"economies":[{"name":"Refinery"}]}`, none},
		{"economy/zero", refinery, `{"economies":[{"name":"Colony","share":100},{"name":"Refinery","share":0}]}`, search.SortNumber(0)},
		{"quantity/missing", stock, `{"name":"A"}`, none},
		{"quantity/null", stock, `{"market":null}`, none},
		{"quantity/empty", stock, `{"market":[]}`, none},
		{"quantity/no_supply", stock, `{"market":[{"commodity":"Tritium","demand":5}]}`, none},
		{"quantity/zero", stock, `{"market":[{"commodity":"Gold","supply":4},{"commodity":"Tritium","supply":0,"demand":5}]}`, search.SortNumber(0)},
	} {
		t.Run(c.name, func(t *testing.T) {
			q := search.StationQuery{Sort: c.order}
			if c.order.By == search.SortQuantity {
				q.Market = buying("Tritium")
			}
			rows, err := decodedStations(t, q, oneRow(c.row))
			if err != nil {
				t.Fatal(err)
			}
			if len(rows) != 1 || rows[0].SortValue != c.want {
				t.Errorf("rows = %+v, want one sorted by %s", rows, c.want)
			}
		})
	}
	for d, want := range map[search.SortDirection]string{search.SortAscending: "Aisling Duval", search.SortDescending: "Yuri Grom"} {
		t.Run("three_powers_"+string(d), func(t *testing.T) {
			rows, err := decodedStations(t, search.StationQuery{Sort: stationOrderBy(search.StationSortSystemPowers, d)},
				oneRow(`{"system_power":["Li Yong-Rui","Yuri Grom","Aisling Duval"]}`))
			if err != nil {
				t.Fatal(err)
			}
			if rows[0].SortValue != search.SortWord(want) {
				t.Errorf("value = %s, want %s", rows[0].SortValue, want)
			}
		})
	}
	t.Run("influence_in_percent", func(t *testing.T) {
		rows, err := decodedStations(t, search.StationQuery{Sort: stationOrderBy(search.StationSortControllingFactionInfluence, search.SortAscending)},
			oneRow(`{"controlling_minor_faction_influence":0.0693}`))
		if err != nil {
			t.Fatal(err)
		}
		if v, ok := rows[0].SortValue.Number(); !ok || math.Abs(v-6.93) > 1e-6 {
			t.Errorf("value = %s, want 6.93", rows[0].SortValue)
		}
	})
	t.Run("visits_of_a_limit", func(t *testing.T) {
		q := search.StationQuery{Visits: []search.VisitLimit{
			{Figure: search.FigureVisits7d, Min: ptr(0.0)}, {Figure: search.FigureVisits6h, Max: ptr(9.0)}, {Figure: search.FigureTrending24h, Max: ptr(9.0)}}}
		rows, err := decodedStations(t, q, []byte(`{"results":[{"visits_6h":0,"visits_7d":4,"visits_12h":2},{"visits_6h":null,"trending_24h":2.02},{"name":"A"}]}`))
		if err != nil {
			t.Fatal(err)
		}
		want := [][]search.VisitCount{
			{{Figure: search.FigureVisits7d, Value: 4}, {Figure: search.FigureVisits6h, Value: 0}},
			{{Figure: search.FigureTrending24h, Value: 2.02}},
			nil,
		}
		for i, s := range rows {
			if !slices.Equal(s.Visits, want[i]) || !s.SortValue.IsNone() {
				t.Errorf("row %d: visits %v and the sort value %s, want %v and none", i, s.Visits, s.SortValue, want[i])
			}
		}
	})
}

// TestStationSortKeyOfAnotherType checks that a key Spansh writes as another
// type fails the search that sorts or limits by it, and no other.
func TestStationSortKeyOfAnotherType(t *testing.T) {
	const row = `{"name":"Daedalus","type":"Orbis Starport","system_name":"Sol","visits_6h":"many","economies":7}`
	limited := search.StationQuery{Visits: []search.VisitLimit{{Figure: search.FigureVisits6h, Min: ptr(1.0)}}}
	for name, c := range map[string]struct {
		q      search.StationQuery
		row    string
		detail string
	}{
		"sorted_by_it":          {search.StationQuery{Sort: stationOrderBy(search.StationSortVisits6h, search.SortAscending)}, row, "the visits_6h of row 0"},
		"limited_by_it":         {limited, row, "the visits_6h of row 0"},
		"an_empty_text_for_one": {search.StationQuery{Sort: stationOrderBy(search.StationSortVisits6h, search.SortAscending)}, `{"visits_6h":""}`, "the visits_6h of row 0"},
		"no_list_of_economies":  {search.StationQuery{Sort: shareOf("Refinery", search.SortAscending)}, row, "the economies of row 0"},
		"a_share_that_is_text":  {search.StationQuery{Sort: shareOf("Refinery", search.SortAscending)}, `{"economies":[{"name":"Refinery","share":"7"}]}`, "the economies of row 0"},
		"a_name_that_is_none":   {search.StationQuery{Sort: shareOf("Refinery", search.SortAscending)}, `{"economies":[{"name":7,"share":7}]}`, "the economies of row 0"},
		"a_word_for_powers":     {search.StationQuery{Sort: stationOrderBy(search.StationSortSystemPowers, search.SortAscending)}, `{"system_power":"Yuri Grom"}`, "the system_power of row 0"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := decodedStations(t, c.q, oneRow(c.row))
			wantDetail(t, asContract(t, err), c.detail)
		})
	}
	for name, q := range map[string]search.StationQuery{
		"a_plain_search":       {},
		"sorted_by_another":    {Sort: stationOrderBy(search.StationSortVisits12h, search.SortAscending)},
		"limited_by_another":   {Visits: []search.VisitLimit{{Figure: search.FigureVisits12h, Min: ptr(1.0)}}},
		"sorted_by_a_quantity": {Market: buying("Tritium"), Sort: stationOrderBy(search.SortQuantity, search.SortAscending)},
	} {
		t.Run(name, func(t *testing.T) {
			if rows, err := decodedStations(t, q, oneRow(row)); err != nil || len(rows) != 1 {
				t.Errorf("%d rows, %v; want one", len(rows), err)
			}
		})
	}
	t.Run("station_market", func(t *testing.T) {
		q := servicedWholeMarket(t, stationMarketCases[0].query)
		req, _, err := seededClient(t).stationSearch(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		page, err := answering(t, stationSearchPath, req, oneRow(row), nil).client.Stations(context.Background(), q)
		if err != nil || len(page.Stations) != 1 {
			t.Errorf("%d rows, %v; want one", len(page.Stations), err)
		}
	})
}

// TestSortedStationRequestsMatchGolden runs each recorded search through
// search.Service and the adapter, on a clock stopped at the time it was sent.
// The replay server fails the test when the request body differs from its golden
// file; the recorded answer must then pass verification, in its order, with
// every row and what it was sorted by.
func TestSortedStationRequestsMatchGolden(t *testing.T) {
	for _, c := range sortedStationCases {
		t.Run(c.golden, func(t *testing.T) {
			r := newReplayAt(t, c.sentAt)
			page, err := r.svc.Stations(context.Background(), c.query)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Stations) != 3 {
				t.Fatalf("%d rows, want the 3 recorded", len(page.Stations))
			}
			var got []search.SortValue
			var prices []int
			for _, s := range page.Stations {
				if c.prices != nil {
					if !s.SortValue.IsNone() {
						t.Errorf("a row by price has the sort value %s", s.SortValue)
					}
					prices = append(prices, s.Market.BuyPrice)
					continue
				}
				got = append(got, s.SortValue)
			}
			if !slices.Equal(got, c.want) || !slices.Equal(prices, c.prices) {
				t.Errorf("sorted by %v and prices %v, want %v and %v", got, prices, c.want, c.prices)
			}
			// A page of one value would pass in either direction.
			if c.prices == nil && c.want[0] == c.want[2] {
				t.Errorf("the page holds one value alone: %s", c.want[0])
			}
			if page.NoSortValueFound {
				t.Error("the page says that nothing found has a value")
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
		})
	}
	t.Run("rows_out_of_order_are_refused", func(t *testing.T) {
		r := stationsAnswering(t, busyStations(), busyStationsSentAt, editedRows(t, "sorted_by_visits", func(rows []map[string]any) []map[string]any {
			slices.Reverse(rows)
			return rows
		}))
		page, err := r.svc.Stations(context.Background(), busyStations())
		wantDetail(t, asContract(t, err), "rows 0 and 1 are not in descending order of visits_6h: 16 before 17")
		if len(page.Stations) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Stations))
		}
	})
}

// TestIgnoredVisitLimitIsCaught serves an answer with a station that breaks a
// limit on a visit figure, as Spansh gives when it ignores a filter.
func TestIgnoredVisitLimitIsCaught(t *testing.T) {
	for _, c := range []struct {
		name   string
		edit   func(row map[string]any)
		detail string
	}{
		{"outside_the_limit", func(row map[string]any) { row["trending_24h"] = 5.5 }, "trending_24h 5.5"},
		{"without_the_figure", func(row map[string]any) { delete(row, "trending_24h") }, "has no trending_24h"},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := stationsAnswering(t, busyStations(), busyStationsSentAt, editedRows(t, "sorted_by_visits", func(rows []map[string]any) []map[string]any {
				c.edit(rows[1])
				return rows
			}))
			page, err := r.svc.Stations(context.Background(), busyStations())
			wantDetail(t, asContract(t, err), c.detail)
			if len(page.Stations) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Stations))
			}
		})
	}
}

// TestRowsShowTheFiguresLimited asks through search.Service for the recorded
// page whose rows hold all seven figures: a row holds those the limits name, as
// recorded and in the limits' order, and none without a limit.
func TestRowsShowTheFiguresLimited(t *testing.T) {
	data := readFile(t, "responses/stations/sorted_by_visits.json")
	var recorded struct {
		Results []map[string]any `json:"results"`
	}
	if err := json.Unmarshal(data, &recorded); err != nil {
		t.Fatal(err)
	}
	for i, row := range recorded.Results {
		for _, f := range search.AllVisitFigures() {
			if _, ok := row[string(f)].(float64); !ok {
				t.Fatalf("recorded row %d has no %s, so what follows shows nothing", i, f)
			}
		}
	}
	two := []search.VisitLimit{{Figure: search.FigureTrending24h, Max: ptr(5.0)}, {Figure: search.FigureVisits6h, Min: ptr(5.0)}}
	for _, c := range []struct {
		name   string
		order  search.SortOrder[search.StationSort]
		visits []search.VisitLimit
	}{
		{"two_limits", stationOrderBy(search.StationSortVisits6h, search.SortDescending), two},
		{"no_limit_sorted_by_visits_6h", stationOrderBy(search.StationSortVisits6h, search.SortDescending), nil},
		{"no_limit", stationOrderBy(search.SortDistance, search.SortAscending), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			q := stationsFromSol(50, c.order, nil, c.visits...)
			rows := slices.Clone(recorded.Results)
			if c.order.By == search.SortDistance {
				slices.SortFunc(rows, func(a, b map[string]any) int {
					return int(math.Copysign(1, a["distance"].(float64)-b["distance"].(float64)))
				})
			}
			answer, err := json.Marshal(map[string]any{"count": 3, "results": rows})
			if err != nil {
				t.Fatal(err)
			}
			page, err := stationsAnswering(t, q, busyStationsSentAt, answer).svc.Stations(context.Background(), q)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Stations) != 3 {
				t.Fatalf("%d rows, want 3", len(page.Stations))
			}
			for i, s := range page.Stations {
				var want []search.VisitCount
				for _, l := range c.visits {
					want = append(want, search.VisitCount{Figure: l.Figure, Value: rows[i][string(l.Figure)].(float64)})
				}
				if !slices.Equal(s.Visits, want) {
					t.Errorf("row %d shows %v, want %v", i, s.Visits, want)
				}
			}
		})
	}
}

// TestRecordedColonyStationsAreMadeUp holds every row of the recorded station
// answers in a system Spansh marks as colonised, or as being colonised, to a
// made-up name, since players choose the names there, and every real_name to
// one. A failure names the file and the row, never the name.
func TestRecordedColonyStationsAreMadeUp(t *testing.T) {
	seen := 0
	for _, s := range seeds(t, replayDir, kindStations) {
		var answer struct {
			Results []struct {
				Name      string `json:"name"`
				RealName  string `json:"real_name"`
				Colonised bool   `json:"system_is_colonised"`
				Colony    bool   `json:"system_is_being_colonised"`
			} `json:"results"`
		}
		if err := json.Unmarshal(s.data, &answer); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		for i, row := range answer.Results {
			if (row.Colonised || row.Colony) && row.Name != "System Colonisation Ship" {
				seen++
				if !strings.Contains(row.Name, "Example ") {
					t.Errorf("%s: row %d is of a colonised system and has a name that is not made up", s.name, i)
				}
			}
			if row.RealName != "" && !strings.HasPrefix(row.RealName, "Example ") {
				t.Errorf("%s: row %d has a real_name that is not made up", s.name, i)
			}
		}
	}
	if seen == 0 {
		t.Error("no station of a colonised system seen in any recorded answer")
	}
}

// TestSelectionOfAnOrderWithNoField checks that a query whose order has no field
// gives an error, the caller's bug and not Spansh's, and no selection: rows read
// without what they were sorted by would look like rows Spansh has no value for.
func TestSelectionOfAnOrderWithNoField(t *testing.T) {
	for name, q := range map[string]search.StationQuery{
		"no_order":                {},
		"an_unknown_order":        {Sort: stationOrderBy("x", search.SortAscending)},
		"price_with_no_market":    {Sort: stationOrderBy(search.SortPrice, search.SortAscending)},
		"quantity_with_no_market": {Sort: stationOrderBy(search.SortQuantity, search.SortAscending), Ships: []string{"Anaconda"}},
	} {
		t.Run(name, func(t *testing.T) {
			sel, err := selectionOf(q)
			if err == nil || isContract(err) {
				t.Errorf("error = %v, want one that is no contract error", err)
			}
			if !reflect.DeepEqual(sel, selection{}) {
				t.Errorf("selection %+v beside the error", sel)
			}
		})
	}
}

// TestEntryOfAnotherShapeAfterTheOneRead checks how far each reading of a list
// goes: an order by one entry stops at the first of its name, so an entry of
// another shape after it is no error, while entryNumbers reads every entry.
func TestEntryOfAnotherShapeAfterTheOneRead(t *testing.T) {
	list := []byte(`[{"name":"Colony","share":9},{"name":"Refinery","share":7},{"name":5,"share":1}]`)
	if v, err := readEntry("name", "share", "Refinery")(list, search.SortAscending); err != nil || v != search.SortNumber(7) {
		t.Errorf("readEntry = %s, %v; want 7", v, err)
	}
	if v, err := readEntry("name", "share", "Tourism")(list, search.SortAscending); err == nil {
		t.Errorf("readEntry of a name the list lacks = %s and no error, want the last entry's", v)
	}
	if numbers, err := entryNumbers(list, "share", "Refinery"); err == nil || numbers != nil {
		t.Errorf("entryNumbers = %v, %v; want an error alone", numbers, err)
	}
}
