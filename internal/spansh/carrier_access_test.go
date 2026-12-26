package spansh

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// carrierRow is a row of a station search answer for a fleet carrier with the
// given carrier_docking_access, written as JSON, or with no such key when
// access is "". more is further keys of the row, each followed by a comma.
func carrierRow(access, more string) string {
	if access != "" {
		more = `"carrier_docking_access":` + access + "," + more
	}
	return `{` + more + `"name":"Example Carrier","type":"Drake-Class Carrier"}`
}

// TestCarrierDockingAccessDecoded checks what the adapter hands on of a
// station row's carrier_docking_access: the domain's word for each of Spansh's
// five names, nothing for anything else, and a contract error for a value that
// is not text, whatever the search asks for beside the stations.
func TestCarrierDockingAccessDecoded(t *testing.T) {
	five := map[string]search.CarrierDockingAccess{
		"All":              search.DockingAll,
		"Friends":          search.DockingFriends,
		"Squadron":         search.DockingSquadron,
		"Squadron Friends": search.DockingSquadronFriends,
		"None":             search.DockingNone,
	}
	row := func(t *testing.T, data string, sel selection) search.Station {
		t.Helper()
		page, err := decodeStations([]byte(`{"count":1,"results":[`+data+`]}`), sel)
		if err != nil {
			t.Fatalf("%s: %v", data, err)
		}
		if len(page.Stations) != 1 {
			t.Fatalf("%s: %d rows, want 1", data, len(page.Stations))
		}
		return page.Stations[0]
	}
	wantAccess := func(t *testing.T, s search.Station, handedOn, access search.CarrierDockingAccess) {
		t.Helper()
		if s.CarrierDockingAccess != handedOn || s.DockingAccess() != access {
			t.Errorf("%s: the adapter hands on %q and the station's access is %q; want %q and %q",
				s.Name, s.CarrierDockingAccess, s.DockingAccess(), handedOn, access)
		}
	}

	t.Run("each_value", func(t *testing.T) {
		for name, want := range five {
			wantAccess(t, row(t, carrierRow(strconv.Quote(name), ""), selection{}), want, want)
		}
		// The hand-written answer, row by row.
		page := decodeFile(t, "carrier_docking_access.json")
		got := map[string]search.CarrierDockingAccess{}
		for _, s := range page.Stations {
			got[s.Name] = s.DockingAccess()
		}
		want := map[string]search.CarrierDockingAccess{
			"Example Carrier All":              search.DockingAll,
			"Example Carrier Friends":          search.DockingFriends,
			"Example Carrier Squadron":         search.DockingSquadron,
			"Example Carrier Squadron Friends": search.DockingSquadronFriends,
			"Example Carrier None":             search.DockingNone,
			"Example Carrier No Key":           search.DockingUnknown,
			"Example Carrier Null":             search.DockingUnknown,
			"Example Carrier Crew Only":        search.DockingUnknown,
			"Example Port":                     "",
			"Example Mega Ship":                "",
		}
		for name, access := range want {
			if a, ok := got[name]; !ok || a != access {
				t.Errorf("%s: access %q (in the answer %t), want %q", name, a, ok, access)
			}
		}
		if len(got) != len(want) {
			t.Errorf("%d rows, want %d", len(got), len(want))
		}
	})

	t.Run("missing_null_or_empty", func(t *testing.T) {
		for _, access := range []string{"", "null", `""`} {
			wantAccess(t, row(t, carrierRow(access, ""), selection{}), "", search.DockingUnknown)
		}
	})

	t.Run("not_mapped", func(t *testing.T) {
		// Spansh's names are matched exactly, and a word of the domain's is
		// no name of Spansh's.
		for _, access := range []string{
			`"Crew Only"`, `"all"`, `"ALL"`, `" All"`, `"SquadronFriends"`, `"squadron_friends"`, `"Unknown"`, `"unknown"`,
		} {
			wantAccess(t, row(t, carrierRow(access, ""), selection{}), "", search.DockingUnknown)
		}
	})

	t.Run("not_a_fleet_carrier", func(t *testing.T) {
		// The adapter reads the key on every row; only the domain's rule
		// gives a station an access, and only a fleet carrier.
		for _, stationType := range []string{"Coriolis Starport", "Mega ship", "Settlement", ""} {
			s := row(t, `{"name":"Example Port","type":`+strconv.Quote(stationType)+`,"carrier_docking_access":"All"}`, selection{})
			wantAccess(t, s, search.DockingAll, "")
		}
	})

	t.Run("not_text_is_a_contract_error", func(t *testing.T) {
		for _, access := range []string{`5`, `true`, `["All"]`, `{"name":"All"}`} {
			data := `{"count":1,"results":[` + carrierRow(access, "") + `]}`
			page, err := decodeStations([]byte(data), selection{})
			asContract(t, err)
			if len(page.Stations) != 0 {
				t.Errorf("%s: %d rows returned with the error", access, len(page.Stations))
			}
		}
	})

	t.Run("in_a_market_search", func(t *testing.T) {
		sel := selectionOf(serviced(t, marketCases[0].query, builderNow))
		s := row(t, carrierRow(`"Squadron"`, `"market":[{"commodity":`+strconv.Quote(sel.commodity)+`,"supply":5,"buy_price":1}],`), sel)
		wantAccess(t, s, search.DockingSquadron, search.DockingSquadron)
		if s.Market == nil {
			t.Error("no market offer: the row was not decoded as a market search's")
		}

		rare := selectionOf(serviced(t, rareGoodsNearSol(), builderNow))
		s = row(t, carrierRow(`"Friends"`, `"market":[{"commodity":"Example Brandy","is_rare":true,"is_home_station":true}],`), rare)
		wantAccess(t, s, search.DockingFriends, search.DockingFriends)
		if len(s.RareGoods) != 1 {
			t.Error("no rare good: the row was not decoded as a rare goods search's")
		}
	})

	t.Run("in_a_ship_search", func(t *testing.T) {
		sel := selection{
			ships:   []string{"Anaconda"},
			modules: []search.ModuleFilter{{Name: "Fuel Scoop"}},
		}
		s := row(t, carrierRow(`"None"`,
			`"ships":[{"name":"Anaconda","price":1}],"modules":[{"name":"Fuel Scoop","class":6,"rating":"A"}],`), sel)
		wantAccess(t, s, search.DockingNone, search.DockingNone)
		if len(s.Ships) != 1 || len(s.Modules) != 1 {
			t.Errorf("%d ship and %d module offers, want one of each", len(s.Ships), len(s.Modules))
		}
	})

	t.Run("in_a_whole_market", func(t *testing.T) {
		sel := selectionOf(servicedWholeMarket(t, stationMarketCases[0].query))
		if !sel.wholeMarket {
			t.Fatalf("selection %+v does not read the whole market", sel)
		}
		s := row(t, carrierRow(`"All"`, `"market":[{"commodity":"Example Ore","category":"Example Metals","supply":5}],`), sel)
		wantAccess(t, s, search.DockingAll, search.DockingAll)
		if len(s.MarketEntries) != 1 {
			t.Error("no market entry: the row was not decoded as a whole market's")
		}
	})
}

// TestCarrierDockingAccessNeverReachesSpansh checks that no request differs
// because of the docking accesses of a query: Spansh's filter on them would
// leave out every station that is no fleet carrier and every carrier it has no
// value for, so the server leaves carriers out itself. The adapter builds the
// same body with and without them, and a search with them through the service
// sends the golden body of the search without them, the only body the replay
// server accepts.
func TestCarrierDockingAccessNeverReachesSpansh(t *testing.T) {
	ctx := context.Background()

	t.Run("the_same_body", func(t *testing.T) {
		for _, c := range []struct {
			name string
			q    search.StationQuery
		}{
			{"stations", repairQuery()},
			{"market", marketCases[0].query},
			{"rare_goods", rareGoodsNearSol()},
			{"ships_and_modules", shipModuleCases[0].query},
		} {
			t.Run(c.name, func(t *testing.T) {
				q := c.q
				q.IncludeFleetCarriers = true
				n := serviced(t, q, builderNow)
				body := func(q search.StationQuery) string {
					t.Helper()
					req, _, err := seededClient(t).stationSearch(ctx, q)
					if err != nil {
						t.Fatal(err)
					}
					data, err := json.Marshal(req)
					if err != nil {
						t.Fatal(err)
					}
					return string(data)
				}
				without := body(n)
				for _, accesses := range [][]search.CarrierDockingAccess{
					{search.DockingAll},
					search.AllCarrierDockingAccesses(),
				} {
					// The adapter is handed accesses here only to show that it
					// reads none: search.Service never hands it any.
					n.CarrierDockingAccesses = accesses
					if with := body(n); with != without {
						t.Errorf("the body with the accesses %q\n%s\ndiffers from the body without them\n%s", accesses, with, without)
					}
				}
				if strings.Contains(without, "carrier_docking_access") {
					t.Errorf("the body names the docking access: %s", without)
				}
			})
		}
	})

	t.Run("through_the_service", func(t *testing.T) {
		// The recorded search that includes fleet carriers, with a docking
		// access: the replay server accepts no body but the golden one of the
		// search without it, and the answer holds no carrier to leave out.
		i := slices.IndexFunc(stationCases, func(c stationCase) bool { return c.golden == "fleet_carriers" })
		if i < 0 {
			t.Fatal("no case that includes fleet carriers")
		}
		r := newReplay(t)
		q := stationCases[i].query
		q.CarrierDockingAccesses = []search.CarrierDockingAccess{search.DockingAll}
		page, err := r.svc.Stations(ctx, q)
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
			t.Errorf("%d searches sent, want the one search of the call", n)
		}
		if len(page.Stations) == 0 || page.CarrierScan == nil || *page.CarrierScan != (search.AbsentScan{Scanned: len(page.Stations)}) {
			t.Errorf("%d rows, scan %+v; want every recorded row kept and counted", len(page.Stations), page.CarrierScan)
		}
	})
}

// TestRecordedCarriersAreMadeUp walks every recorded answer of the station
// search and holds every row of a fleet carrier to three rules: its name
// starts with "Example Carrier", its market_id and id are below 1,000, and it
// has no carrier_name. A fleet carrier is a player's own, so no name, callsign
// or id of a real one may be in the repository. A failure names the file and
// the row, never the name.
func TestRecordedCarriersAreMadeUp(t *testing.T) {
	seen := 0
	for _, s := range seeds(t, replayDir, kindStations) {
		var answer struct {
			Results []map[string]json.RawMessage `json:"results"`
		}
		if err := json.Unmarshal(s.data, &answer); err != nil {
			t.Fatalf("%s: %v", s.name, err)
		}
		for i, row := range answer.Results {
			if string(row["type"]) != strconv.Quote(classTypes[search.ClassFleetCarrier]) {
				continue
			}
			seen++
			if problem := carrierProblem(row); problem != "" {
				t.Errorf("%s: row %d: %s", s.name, i, problem)
			}
		}
	}
	if seen == 0 {
		t.Error("no fleet carrier seen in any recorded station answer")
	}
	t.Run("the_check_can_fail", func(t *testing.T) {
		const made = `"name":"Example Carrier A","market_id":999,"id":"999"`
		for _, data := range []string{
			`{"name":"Another A","market_id":999,"id":"999"}`,
			`{"market_id":999,"id":"999"}`,
			`{"name":"Example Carrier A","market_id":1000,"id":"999"}`,
			`{"name":"Example Carrier A","market_id":999,"id":"1000"}`,
			`{"name":"Example Carrier A","id":"999"}`,
			`{"name":"Example Carrier A","market_id":999}`,
			`{` + made + `,"carrier_name":"Example"}`,
		} {
			var row map[string]json.RawMessage
			if err := json.Unmarshal([]byte(data), &row); err != nil {
				t.Fatal(err)
			}
			if carrierProblem(row) == "" {
				t.Errorf("%s passes", data)
			}
		}
		var row map[string]json.RawMessage
		if err := json.Unmarshal([]byte(`{`+made+`}`), &row); err != nil {
			t.Fatal(err)
		}
		if problem := carrierProblem(row); problem != "" {
			t.Errorf("a made-up carrier fails: %s", problem)
		}
	})
}

// carrierProblem says why row, a fleet carrier of a recorded station answer,
// may be a real one, or "" when it is made up. It quotes nothing of the row.
func carrierProblem(row map[string]json.RawMessage) string {
	var name string
	if err := json.Unmarshal(row["name"], &name); err != nil || !strings.HasPrefix(name, "Example Carrier") {
		return "the name does not start with Example Carrier"
	}
	// id is written as text in a recorded row and market_id as a number.
	for _, key := range []string{"market_id", "id"} {
		n, err := strconv.ParseUint(strings.Trim(string(row[key]), `"`), 10, 64)
		if err != nil || n >= 1000 {
			return fmt.Sprintf("the %s is missing or not below 1,000", key)
		}
	}
	if _, ok := row["carrier_name"]; ok {
		return "it has a carrier_name"
	}
	return ""
}
