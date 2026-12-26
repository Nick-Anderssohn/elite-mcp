package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// The tests of this file cover who may dock at a fleet carrier: the one rule
// of a station's access, the query's list of accesses, and the leaving out of
// the other carriers, which Service does itself.

func TestCarrierDockingAccessOf(t *testing.T) {
	of := func(c search.StationClass, given search.CarrierDockingAccess) search.CarrierDockingAccess {
		return search.Station{Class: c, CarrierDockingAccess: given}.DockingAccess()
	}
	t.Run("each_value", func(t *testing.T) {
		for _, a := range search.AllCarrierDockingAccesses() {
			if got := of(search.ClassFleetCarrier, a); got != a {
				t.Errorf("a carrier given %q has the access %q", a, got)
			}
		}
	})
	t.Run("nothing_is_unknown", func(t *testing.T) {
		if got := of(search.ClassFleetCarrier, ""); got != search.DockingUnknown {
			t.Errorf("a carrier given no access has %q, want unknown", got)
		}
	})
	t.Run("outside_the_set_is_unknown", func(t *testing.T) {
		for _, a := range []search.CarrierDockingAccess{"All", "Squadron Friends", "crew_only", " "} {
			if got := of(search.ClassFleetCarrier, a); got != search.DockingUnknown {
				t.Errorf("a carrier given %q has %q, want unknown", a, got)
			}
		}
	})
	t.Run("none_is_not_unknown", func(t *testing.T) {
		if got := of(search.ClassFleetCarrier, "none"); got != search.DockingNone || got == search.DockingUnknown {
			t.Errorf("a carrier given none has %q, want none", got)
		}
	})
	t.Run("no_fleet_carrier_has_none", func(t *testing.T) {
		for _, c := range append(search.AllStationClasses(), "") {
			if c == search.ClassFleetCarrier {
				continue
			}
			for _, a := range append(search.AllCarrierDockingAccesses(), "", "crew_only") {
				if got := of(c, a); got != "" {
					t.Errorf("a station of the class %q given %q has the access %q, want the empty value", c, a, got)
				}
			}
		}
	})
}

func TestStationQueryCarrierDockingAccess(t *testing.T) {
	query := func(accesses ...search.CarrierDockingAccess) search.StationQuery {
		return search.StationQuery{ReferenceSystem: "Sol", IncludeFleetCarriers: true, CarrierDockingAccesses: accesses}
	}
	normalized := func(t *testing.T, q search.StationQuery) search.StationQuery {
		t.Helper()
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	refused := func(t *testing.T, q search.StationQuery, problem search.Problem, value string) {
		t.Helper()
		_, err := q.Normalize()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("Normalize = %v, want *InvalidQueryError", err)
		}
		want := search.InvalidQueryError{Field: "CarrierDockingAccesses", Problem: problem, Value: value}
		if *iq != want {
			t.Errorf("error = %+v, want %+v", *iq, want)
		}
	}

	t.Run("in_set", func(t *testing.T) {
		all := search.AllCarrierDockingAccesses()
		if n := normalized(t, query(all...)); !slices.Equal(n.CarrierDockingAccesses, all) {
			t.Errorf("accesses = %q, want %q", n.CarrierDockingAccesses, all)
		}
	})
	t.Run("repeats_dropped", func(t *testing.T) {
		n := normalized(t, query("unknown", "all", "unknown", "all"))
		if want := []search.CarrierDockingAccess{"unknown", "all"}; !slices.Equal(n.CarrierDockingAccesses, want) {
			t.Errorf("accesses = %q, want %q", n.CarrierDockingAccesses, want)
		}
	})
	t.Run("outside_set", func(t *testing.T) {
		for _, bad := range []search.CarrierDockingAccess{"Squadron Friends", "All", "crew_only", ""} {
			refused(t, query("all", bad), search.ProblemNotInSet, string(bad))
		}
	})
	t.Run("empty_is_not_given", func(t *testing.T) {
		for _, carriers := range []bool{true, false} {
			none := search.StationQuery{ReferenceSystem: "Sol", IncludeFleetCarriers: carriers}
			empty := none
			empty.CarrierDockingAccesses = []search.CarrierDockingAccess{}
			if a, b := normalized(t, empty), normalized(t, none); !reflect.DeepEqual(a, b) {
				t.Errorf("carriers %t: an empty list normalised to\n%+v\nwant, as with none,\n%+v", carriers, a, b)
			}
		}
	})
	t.Run("needs_include_fleet_carriers", func(t *testing.T) {
		for _, first := range search.AllCarrierDockingAccesses() {
			q := query(first, "all", "none")
			q.IncludeFleetCarriers = false
			refused(t, q, search.ProblemNeedsFleetCarriers, string(first))
			// The settlements' switch adds no carrier.
			q.IncludeSettlements = true
			refused(t, q, search.ProblemNeedsFleetCarriers, string(first))
		}
	})
	t.Run("copied", func(t *testing.T) {
		in := []search.CarrierDockingAccess{"all", "friends"}
		n := normalized(t, query(in...))
		n.CarrierDockingAccesses[0] = "none"
		if in[0] != "all" {
			t.Error("writing into the normalised list changed the caller's")
		}
	})
}

// carrier returns row as a fleet carrier the source gives access for.
func carrier(row search.Station, access search.CarrierDockingAccess) search.Station {
	row.Class, row.CarrierDockingAccess = search.ClassFleetCarrier, access
	return row
}

// accessPage is a page of ten rows, nearest first, of a search whose total is
// 57: stations 1, 5 and 9, the second a settlement and the third with an
// access no station should have; carriers 2 to 4 and 6 to 8, one of each word
// of the source and one with none; and carrier 10, of a word that is no
// access.
func accessPage() search.StationPage {
	row := func(id uint64) search.Station {
		return search.Station{MarketID: id, Name: "Example", Class: search.ClassStation, DistanceLY: float64(id), LargestPad: search.PadLarge}
	}
	settlement, marked := row(5), row(9)
	settlement.Class = search.ClassSettlement
	marked.CarrierDockingAccess = search.DockingFriends
	return search.StationPage{
		Stations: []search.Station{
			row(1), carrier(row(2), "all"), carrier(row(3), "friends"), carrier(row(4), "squadron"), settlement,
			carrier(row(6), "squadron_friends"), carrier(row(7), "none"), carrier(row(8), ""), marked, carrier(row(10), "crew_only"),
		},
		Total: 57,
	}
}

func TestCarrierDockingAccessFilter(t *testing.T) {
	ctx := context.Background()
	type accesses = []search.CarrierDockingAccess
	source := func(p search.StationPage) *fakeSource {
		src := shipModuleSource(p)
		src.stationNames = []string{"Example"}
		return src
	}
	// run asks q with the accesses given, fleet carriers and settlements
	// included.
	run := func(t *testing.T, p search.StationPage, q search.StationQuery, given accesses) (*fakeSource, search.StationPage, error) {
		t.Helper()
		src := source(p)
		q.ReferenceSystem, q.IncludeFleetCarriers, q.IncludeSettlements = "Sol", true, true
		q.CarrierDockingAccesses = given
		got, err := search.NewService(src, fixedNow).Stations(ctx, q)
		return src, got, err
	}
	ids := func(p search.StationPage) []uint64 {
		var out []uint64
		for _, s := range p.Stations {
			out = append(out, s.MarketID)
		}
		return out
	}
	wantPage := func(t *testing.T, p search.StationPage, rows []uint64, scan search.AbsentScan) {
		t.Helper()
		if !slices.Equal(ids(p), rows) {
			t.Errorf("rows %v, want %v", ids(p), rows)
		}
		if p.CarrierScan == nil || *p.CarrierScan != scan {
			t.Errorf("counts %+v, want %+v", p.CarrierScan, scan)
		}
	}
	// filtered runs q, whose page is p, and checks the rows and counts.
	filtered := func(t *testing.T, p search.StationPage, q search.StationQuery, given accesses, rows []uint64, scan search.AbsentScan) search.StationPage {
		t.Helper()
		_, got, err := run(t, p, q, given)
		if err != nil {
			t.Fatal(err)
		}
		wantPage(t, got, rows, scan)
		return got
	}

	t.Run("carriers_narrowed", func(t *testing.T) {
		for access, id := range map[search.CarrierDockingAccess]uint64{
			"all": 2, "friends": 3, "squadron": 4, "squadron_friends": 6, "none": 7,
		} {
			rows := []uint64{1, 5, 9, id}
			slices.Sort(rows)
			filtered(t, accessPage(), search.StationQuery{}, accesses{access}, rows, search.AbsentScan{Scanned: 10, Dropped: 6})
		}
		// Any of the accesses given, in the page's order.
		filtered(t, accessPage(), search.StationQuery{}, accesses{"none", "all"}, []uint64{1, 2, 5, 7, 9},
			search.AbsentScan{Scanned: 10, Dropped: 5})
		filtered(t, accessPage(), search.StationQuery{}, search.AllCarrierDockingAccesses(),
			[]uint64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}, search.AbsentScan{Scanned: 10})
	})

	t.Run("other_stations_kept", func(t *testing.T) {
		p := accessPage()
		p.Stations = slices.DeleteFunc(p.Stations, func(s search.Station) bool { return s.Class == search.ClassFleetCarrier })
		for _, access := range search.AllCarrierDockingAccesses() {
			got := filtered(t, p, search.StationQuery{}, accesses{access}, []uint64{1, 5, 9}, search.AbsentScan{Scanned: 3})
			if !reflect.DeepEqual(got.Stations, p.Stations) {
				t.Errorf("%s: rows = %+v, want the source's own", access, got.Stations)
			}
		}
	})

	t.Run("unknown_only_when_asked_for", func(t *testing.T) {
		// Carrier 8 has no word from the source, and carrier 10 one the
		// domain does not know.
		filtered(t, accessPage(), search.StationQuery{}, accesses{"all", "friends", "squadron", "squadron_friends", "none"},
			[]uint64{1, 2, 3, 4, 5, 6, 7, 9}, search.AbsentScan{Scanned: 10, Dropped: 2})
		filtered(t, accessPage(), search.StationQuery{}, accesses{"unknown"},
			[]uint64{1, 5, 8, 9, 10}, search.AbsentScan{Scanned: 10, Dropped: 5})
	})

	t.Run("counted", func(t *testing.T) {
		p := accessPage()
		// Counts a source sets are not taken.
		p.CarrierScan = &search.AbsentScan{Scanned: 99, Dropped: 98}
		got := filtered(t, p, search.StationQuery{Page: 2, Limit: 10}, accesses{"all"}, []uint64{1, 2, 5, 9},
			search.AbsentScan{Scanned: 10, Dropped: 6})
		if got.Total != 57 || got.Page != 2 || got.Limit != 10 {
			t.Errorf("total %d, page %d, limit %d; want the source's total 57, page 2, limit 10", got.Total, got.Page, got.Limit)
		}
		filtered(t, search.StationPage{}, search.StationQuery{}, accesses{"all"}, nil, search.AbsentScan{})
	})

	t.Run("whole_page_left_out", func(t *testing.T) {
		p := accessPage()
		p.Stations = p.Stations[1:4]
		got := filtered(t, p, search.StationQuery{Limit: 3}, accesses{"unknown"}, nil, search.AbsentScan{Scanned: 3, Dropped: 3})
		if got.Total != 57 {
			t.Errorf("total %d, want the source's 57", got.Total)
		}
	})

	t.Run("verified_before_left_out", func(t *testing.T) {
		// Only carrier 7, the seventh row, breaks each query. It would be
		// left out for its access, and still proves the source ignored a
		// filter.
		p := accessPage()
		p.Stations = p.Stations[:7]
		for i := range 6 {
			p.Stations[i].Services = []search.StationService{search.ServiceRepair}
		}
		for name, q := range map[string]search.StationQuery{
			"distance": {MaxDistanceLY: 6},
			"services": {Services: []search.StationService{search.ServiceRepair}},
		} {
			_, got, err := run(t, p, q, accesses{"all"})
			wantBreach(t, err, "row 6")
			if !reflect.DeepEqual(got, search.StationPage{}) {
				t.Errorf("%s: page = %+v, want empty", name, got)
			}
			// Without that row the page answers the query.
			rest := p
			rest.Stations = p.Stations[:6]
			if _, _, err := run(t, rest, q, accesses{"all"}); err != nil {
				t.Errorf("%s: the page without the row: %v", name, err)
			}
		}
	})

	t.Run("never_handed_to_the_source", func(t *testing.T) {
		for name, q := range map[string]search.StationQuery{
			"alone":             {},
			"services":          {Services: []search.StationService{search.ServiceRepair}, UpdatedAfter: fixedNow().Add(-time.Hour)},
			"commodity":         {Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy}},
			"rare_goods":        {HomeRareGoods: true},
			"ships_and_modules": {Ships: []string{"Anaconda"}, Modules: []search.ModuleFilter{module("Frame Shift Drive", 5, "A")}},
			"station_name":      {StationName: "Example"},
		} {
			t.Run(name, func(t *testing.T) {
				without, _, err := run(t, search.StationPage{}, q, nil)
				if err != nil {
					t.Fatal(err)
				}
				with, _, err := run(t, search.StationPage{}, q, accesses{"all", "unknown"})
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(with.calls, without.calls) {
					t.Errorf("calls with the accesses %q, without %q", with.calls, without.calls)
				}
				if len(with.queries) != 1 || !reflect.DeepEqual(with.queries, without.queries) {
					t.Errorf("handed on with the accesses:\n%+v\nwithout:\n%+v", with.queries, without.queries)
				}
				if got := with.queries[0].CarrierDockingAccesses; got != nil {
					t.Errorf("the source was handed the accesses %q", got)
				}
			})
		}
	})

	t.Run("no_counts_without_it", func(t *testing.T) {
		for _, given := range []accesses{nil, {}} {
			p := accessPage()
			p.CarrierScan = &search.AbsentScan{Scanned: 99, Dropped: 98}
			_, got, err := run(t, p, search.StationQuery{}, given)
			if err != nil {
				t.Fatal(err)
			}
			if got.CarrierScan != nil || len(got.Stations) != 10 {
				t.Errorf("counts %+v, %d rows; want none and every row", got.CarrierScan, len(got.Stations))
			}
		}
	})

	t.Run("no_search_made", func(t *testing.T) {
		q := search.StationQuery{UpdatedAfter: fixedNow().Add(time.Hour), Page: 1, Limit: 5}
		src, got, err := run(t, accessPage(), q, accesses{"all"})
		if err != nil {
			t.Fatal(err)
		}
		want := search.StationPage{Reference: sol, Page: 1, Limit: 5, CarrierScan: &search.AbsentScan{}}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("page = %+v, want %+v", got, want)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("the source was asked for a search")
		}
		if _, got, err = run(t, accessPage(), q, nil); err != nil || got.CarrierScan != nil {
			t.Errorf("without accesses: counts %+v, error %v; want none", got.CarrierScan, err)
		}
	})

	t.Run("with_a_commodity", func(t *testing.T) {
		at := func(id uint64, price int) search.Station {
			return marketRow(id, float64(id), search.MarketOffer{Commodity: "Tritium", BuyPrice: price, Supply: 5000}, time.Hour)
		}
		p := search.StationPage{Stations: []search.Station{
			carrier(at(4, 100), "squadron"), carrier(at(2, 200), "all"), at(3, 300), carrier(at(1, 400), ""),
		}, Total: 4}
		got := filtered(t, p, marketQuery("Tritium", search.SideBuy, 1000), accesses{"all"}, []uint64{2, 3},
			search.AbsentScan{Scanned: 4, Dropped: 2})
		if got.Market == nil || got.Market.Commodity != "Tritium" || got.Stations[0].Market == nil {
			t.Errorf("market part %+v, first row's offer %+v; want both", got.Market, got.Stations[0].Market)
		}
	})

	t.Run("with_rare_goods", func(t *testing.T) {
		p := rarePage()
		p.Stations[0] = carrier(p.Stations[0], "none")
		p.Stations[1] = carrier(p.Stations[1], "all")
		// The rows kept are trimmed as ever.
		for len(p.Stations[1].RareGoods) <= search.MaxRareGoods {
			p.Stations[1].RareGoods = append(p.Stations[1].RareGoods, homeGood("Example Good"))
		}
		got := filtered(t, p, rareGoodsQuery(), accesses{"all"}, []uint64{2, 3}, search.AbsentScan{Scanned: 3, Dropped: 1})
		if s := got.Stations[0]; len(s.RareGoods) != search.MaxRareGoods || s.RareGoodsOmitted != 1 {
			t.Errorf("first row keeps %d rare goods and omits %d, want %d and 1", len(s.RareGoods), s.RareGoodsOmitted, search.MaxRareGoods)
		}
	})

	t.Run("with_ships_and_modules", func(t *testing.T) {
		p := shipsAndModulesPage()
		p.Stations[0] = carrier(p.Stations[0], "friends")
		p.Stations[2] = carrier(p.Stations[2], "")
		got := filtered(t, p, shipsAndModulesRaw(), accesses{"unknown"}, []uint64{2, 3}, search.AbsentScan{Scanned: 3, Dropped: 1})
		if s := got.Stations[0]; len(s.Ships) != 2 || len(s.Modules) != 2 {
			t.Errorf("first row = %+v, want its offers", s)
		}
	})

	t.Run("with_a_station_name", func(t *testing.T) {
		filtered(t, accessPage(), search.StationQuery{StationName: "example"}, accesses{"squadron"}, []uint64{1, 4, 5, 9},
			search.AbsentScan{Scanned: 10, Dropped: 6})
	})
}
