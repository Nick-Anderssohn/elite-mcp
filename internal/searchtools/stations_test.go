package searchtools_test

import (
	"encoding/json"
	"errors"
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
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// solPage is a one-row page from Sol, enough for a call to succeed.
func solPage() search.StationPage {
	return search.StationPage{
		Reference: search.System{Name: "Sol"},
		Stations: []search.Station{{
			Name: "Abraham Lincoln", Type: "Orbis Starport", Class: search.ClassStation, SystemName: "Sol",
			LargestPad: search.PadLarge, UpdatedAt: fixedNow.Add(-time.Hour),
		}},
		Total: 1, Limit: search.DefaultLimit,
	}
}

func TestFindStationsBuildsQuery(t *testing.T) {
	cases := []struct {
		name  string
		args  map[string]any
		check func(t *testing.T, q search.StationQuery)
	}{
		{"reference_system", map[string]any{}, func(t *testing.T, q search.StationQuery) {
			if q.ReferenceSystem != "Sol" {
				t.Errorf("ReferenceSystem = %q, want Sol", q.ReferenceSystem)
			}
		}},
		{"max_distance_ly", map[string]any{"max_distance_ly": 42.5}, func(t *testing.T, q search.StationQuery) {
			if q.MaxDistanceLY != 42.5 {
				t.Errorf("MaxDistanceLY = %v, want 42.5", q.MaxDistanceLY)
			}
		}},
		{"services", map[string]any{"services": []string{"record_cleaner", "shipyard"}}, func(t *testing.T, q search.StationQuery) {
			want := []search.StationService{search.ServiceRecordCleaner, search.ServiceShipyard}
			if !reflect.DeepEqual(q.Services, want) {
				t.Errorf("Services = %v, want %v", q.Services, want)
			}
		}},
		{"material_trader", map[string]any{"material_trader": []string{"raw", "encoded"}}, func(t *testing.T, q search.StationQuery) {
			want := []search.MaterialTrader{search.TraderRaw, search.TraderEncoded}
			if !reflect.DeepEqual(q.MaterialTraders, want) {
				t.Errorf("MaterialTraders = %v, want %v", q.MaterialTraders, want)
			}
		}},
		{"technology_broker", map[string]any{"technology_broker": []string{"guardian"}}, func(t *testing.T, q search.StationQuery) {
			want := []search.TechBroker{search.BrokerGuardian}
			if !reflect.DeepEqual(q.TechBrokers, want) {
				t.Errorf("TechBrokers = %v, want %v", q.TechBrokers, want)
			}
		}},
		{"large_pad_only", map[string]any{"large_pad_only": true}, func(t *testing.T, q search.StationQuery) {
			if !q.LargePadOnly {
				t.Error("LargePadOnly = false, want true")
			}
		}},
		{"max_arrival_ls", map[string]any{"max_arrival_ls": 2000}, func(t *testing.T, q search.StationQuery) {
			if q.MaxArrivalLS != 2000 {
				t.Errorf("MaxArrivalLS = %v, want 2000", q.MaxArrivalLS)
			}
		}},
		{"location_orbital", map[string]any{"location": "orbital"}, func(t *testing.T, q search.StationQuery) {
			if q.Location != search.LocationOrbital {
				t.Errorf("Location = %q, want %q", q.Location, search.LocationOrbital)
			}
		}},
		{"location_planetary", map[string]any{"location": "planetary"}, func(t *testing.T, q search.StationQuery) {
			if q.Location != search.LocationPlanetary {
				t.Errorf("Location = %q, want %q", q.Location, search.LocationPlanetary)
			}
		}},
		{"location_any", map[string]any{"location": "any"}, func(t *testing.T, q search.StationQuery) {
			if q.Location != search.LocationAny {
				t.Errorf("Location = %q, want %q", q.Location, search.LocationAny)
			}
		}},
		{"include_fleet_carriers", map[string]any{"include_fleet_carriers": true}, func(t *testing.T, q search.StationQuery) {
			if !q.IncludeFleetCarriers || q.IncludeSettlements {
				t.Errorf("IncludeFleetCarriers, IncludeSettlements = %t, %t; want true, false", q.IncludeFleetCarriers, q.IncludeSettlements)
			}
		}},
		{"include_settlements", map[string]any{"include_settlements": true}, func(t *testing.T, q search.StationQuery) {
			if !q.IncludeSettlements || q.IncludeFleetCarriers {
				t.Errorf("IncludeSettlements, IncludeFleetCarriers = %t, %t; want true, false", q.IncludeSettlements, q.IncludeFleetCarriers)
			}
		}},
		{"limit", map[string]any{"limit": search.MaxLimit}, func(t *testing.T, q search.StationQuery) {
			if q.Limit != search.MaxLimit {
				t.Errorf("Limit = %d, want %d", q.Limit, search.MaxLimit)
			}
		}},
		{"page", map[string]any{"page": 3}, func(t *testing.T, q search.StationQuery) {
			if q.Page != 3 {
				t.Errorf("Page = %d, want 3", q.Page)
			}
		}},
		{"government", map[string]any{"government": []string{"criminal", "prison_colony"}}, func(t *testing.T, q search.StationQuery) {
			want := []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony}
			if !reflect.DeepEqual(q.Governments, want) {
				t.Errorf("Governments = %v, want %v", q.Governments, want)
			}
		}},
		{"station_types", map[string]any{"station_types": []string{"planetary_port", "planetary_outpost"}}, func(t *testing.T, q search.StationQuery) {
			want := []search.StationType{search.StationTypePlanetaryPort, search.StationTypePlanetaryOutpost}
			if !reflect.DeepEqual(q.StationTypes, want) {
				t.Errorf("StationTypes = %v, want %v", q.StationTypes, want)
			}
		}},
		{"prohibited_commodity", map[string]any{"prohibited_commodity": "narcotics"}, func(t *testing.T, q search.StationQuery) {
			// The tool passes the caller's text on; the service resolves it.
			if q.ProhibitedCommodity != "narcotics" {
				t.Errorf("ProhibitedCommodity = %q, want narcotics", q.ProhibitedCommodity)
			}
		}},
		{"updated_after", map[string]any{"updated_after": "2026-12-09T07:00:00+01:00"}, func(t *testing.T, q search.StationQuery) {
			if want := time.Date(2026, time.December, 9, 6, 0, 0, 0, time.UTC); !q.UpdatedAfter.Equal(want) {
				t.Errorf("UpdatedAfter = %v, want %v", q.UpdatedAfter, want)
			}
		}},
		{"updated_after_date", map[string]any{"updated_after": "2026-12-09"}, func(t *testing.T, q search.StationQuery) {
			// A date is the start of that day in UTC.
			if want := time.Date(2026, time.December, 9, 0, 0, 0, 0, time.UTC); !q.UpdatedAfter.Equal(want) || q.UpdatedAfter.Location() != time.UTC {
				t.Errorf("UpdatedAfter = %v, want %v", q.UpdatedAfter, want)
			}
		}},
		{"absent_values", map[string]any{}, func(t *testing.T, q search.StationQuery) {
			// Absent values mean "no limit" and "the default". Whether the
			// SDK filled a schema default in or not, the query must
			// normalise to the same as one that names only the system.
			got, err := q.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			want, err := search.StationQuery{ReferenceSystem: "Sol"}.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("normalised query = %+v, want %+v", got, want)
			}
			if q.MaxDistanceLY != 0 || q.MaxArrivalLS != 0 {
				t.Errorf("MaxDistanceLY, MaxArrivalLS = %v, %v; want 0 (no limit)", q.MaxDistanceLY, q.MaxArrivalLS)
			}
			if q.Services != nil || q.MaterialTraders != nil || q.TechBrokers != nil || q.LargePadOnly ||
				q.Governments != nil || q.StationTypes != nil || q.ProhibitedCommodity != "" || !q.UpdatedAfter.IsZero() {
				t.Errorf("query has a filter that was not asked for: %+v", q)
			}
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			fake := &fakeSearcher{page: solPage()}
			cs, _ := connect(t, fake, fixedNow)
			args := map[string]any{"reference_system": "Sol"}
			for k, v := range c.args {
				args[k] = v
			}
			mcptest.Answer(t, call(t, cs, args))
			c.check(t, fake.lastQuery(t))
		})
	}
}

func TestFindStationsBuildsOutput(t *testing.T) {
	// A time zone other than UTC, to show updated_at is written in UTC.
	cet := time.FixedZone("CET", 3600)
	page := search.StationPage{
		Reference: search.System{ID: 10477373803, Name: "Sol"},
		Stations: []search.Station{
			{
				MarketID: 128016640, Name: "Abraham Lincoln", Type: "Orbis Starport", Class: search.ClassStation,
				SystemName: "Sol", DistanceLY: 0, ArrivalLS: 496.5, LargestPad: search.PadLarge,
				Services:       []search.StationService{search.ServiceMarket, search.ServiceMaterialTrader, search.ServiceTechnologyBroker},
				MaterialTrader: search.TraderRaw, TechBroker: search.BrokerGuardian,
				UpdatedAt: fixedNow.Add(-(49*time.Hour + 59*time.Minute)).In(cet),
			},
			{
				MarketID: 3700000000, Name: "Test Carrier XKX-00Q", Type: "Drake-Class Carrier", Class: search.ClassFleetCarrier,
				SystemName: "Alpha Centauri", DistanceLY: 4.37761, ArrivalLS: 12.49, LargestPad: search.PadLarge,
				Services:             nil, // a station offering none of the known services
				CarrierDockingAccess: search.DockingSquadronFriends,
				UpdatedAt:            fixedNow.Add(-30 * time.Minute),
			},
			{
				MarketID: 3900000001, Name: "Test Settlement", Type: "Odyssey Settlement", Class: search.ClassSettlement,
				SystemName: "Barnard's Star", DistanceLY: 5.956, ArrivalLS: 30.0, Planetary: true, LargestPad: search.PadUnknown,
				Services: []search.StationService{search.ServiceBartender},
				// A source clock ahead of ours, within the skew: the row is 0 hours old.
				UpdatedAt: fixedNow.Add(4 * time.Minute),
			},
		},
		Total: 31, Page: 1, Limit: 3,
	}
	fake := &fakeSearcher{page: page}
	cs, _ := connect(t, fake, fixedNow)
	_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "sol", "page": 1, "limit": 3}))

	want := map[string]any{
		"reference_system": "Sol",
		"stations": []any{
			map[string]any{
				"name": "Abraham Lincoln", "system": "Sol", "type": "Orbis Starport", "kind": "station",
				"distance_ly": 0.0, "arrival_ls": 497.0, "largest_pad": "large", "planetary": false,
				"services":        []any{"market", "material_trader", "technology_broker"},
				"material_trader": "raw", "technology_broker": "guardian",
				"updated_at": "3311-03-12T10:01:00Z", "age_hours": 49.0,
			},
			map[string]any{
				"name": "Test Carrier XKX-00Q", "system": "Alpha Centauri", "type": "Drake-Class Carrier", "kind": "fleet_carrier",
				"distance_ly": 4.38, "arrival_ls": 12.0, "largest_pad": "large", "planetary": false,
				"carrier_docking_access": "squadron_friends", "carrier_record_updated_at": "3311-03-14T11:30:00Z",
				"services":   []any{},
				"updated_at": "3311-03-14T11:30:00Z", "age_hours": 0.0,
			},
			map[string]any{
				"name": "Test Settlement", "system": "Barnard's Star", "type": "Odyssey Settlement", "kind": "settlement",
				"distance_ly": 5.96, "arrival_ls": 30.0, "largest_pad": "unknown", "planetary": true,
				"services":   []any{"bartender"},
				"updated_at": "3311-03-14T12:04:00Z", "age_hours": 0.0,
			},
		},
		"total":           31.0,
		"total_is_capped": false,
		"page":            1.0,
		"next_page":       2.0,
		"data_source":     got["data_source"], // checked below
	}
	if !reflect.DeepEqual(got, want) {
		gb, _ := json.MarshalIndent(got, "", "  ")
		wb, _ := json.MarshalIndent(want, "", "  ")
		t.Errorf("output:\n%s\nwant:\n%s", gb, wb)
	}
	if ds, _ := got["data_source"].(string); !strings.Contains(ds, "Spansh") || !strings.Contains(ds, "players") {
		t.Errorf("data_source = %q, want it to name Spansh and say the data is reported by players", ds)
	}
	if strings.Contains(fmt.Sprint(got), "128016640") || strings.Contains(fmt.Sprint(got), "10477373803") {
		t.Errorf("output carries an id: %v", got)
	}

	t.Run("next_page", func(t *testing.T) {
		cases := []struct {
			name         string
			total, page  int
			rows, limit  int
			capped       bool
			wantNextPage any // nil when absent
		}{
			{"more_after_first", 30, 0, 10, 10, false, 1.0},
			{"last_page_full", 30, 2, 10, 10, false, nil},
			{"last_page_short", 25, 2, 5, 10, false, nil},
			{"capped_full_page", 30, 2, 10, 10, true, 3.0},
			{"capped_short_page", 30, 2, 4, 10, true, nil},
		}
		for _, c := range cases {
			t.Run(c.name, func(t *testing.T) {
				p := search.StationPage{Reference: search.System{Name: "Sol"}, Total: c.total, TotalIsCapped: c.capped, Page: c.page, Limit: c.limit}
				for i := range c.rows {
					p.Stations = append(p.Stations, search.Station{
						Name: fmt.Sprintf("Station %d", i), Class: search.ClassStation, SystemName: "Sol",
						DistanceLY: float64(i), LargestPad: search.PadLarge, UpdatedAt: fixedNow,
					})
				}
				cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
				_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol", "page": c.page}))
				next, present := got["next_page"]
				if c.wantNextPage == nil && present {
					t.Errorf("next_page = %v, want it absent", next)
				}
				if c.wantNextPage != nil && next != c.wantNextPage {
					t.Errorf("next_page = %v, want %v", next, c.wantNextPage)
				}
				if got["total_is_capped"] != c.capped {
					t.Errorf("total_is_capped = %v, want %v", got["total_is_capped"], c.capped)
				}
				if _, ok := got["hint"]; ok {
					t.Errorf("a page with rows has a hint: %v", got["hint"])
				}
			})
		}
	})
}

func TestZeroResultsIsANormalAnswer(t *testing.T) {
	cases := []struct {
		name     string
		args     map[string]any
		page     search.StationPage
		wantHint []string // each must appear in the hint
		notHint  []string // none may appear in the hint
	}{
		{
			name: "narrow_search",
			args: map[string]any{
				"reference_system": "Sol", "max_distance_ly": 10, "max_arrival_ls": 500,
				"services": []string{"shipyard"}, "technology_broker": []string{"guardian"},
				"large_pad_only": true, "location": "orbital",
			},
			page: search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"No station matched", "Sol", "max_distance_ly", "max_arrival_ls", "services",
				"technology_broker", "large_pad_only", "location", "include_fleet_carriers", "include_settlements"},
			notHint: []string{"material_trader"},
		},
		{
			name: "nothing_left_to_widen",
			args: map[string]any{
				"reference_system": "Sol", "include_fleet_carriers": true, "include_settlements": true,
			},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"No station matched", "no filter left to widen"},
		},
		{
			// One kind named again and again is still one kind: the list is
			// as long as the whole set, and the search can still be widened.
			name: "repeated_kinds_still_narrow",
			args: map[string]any{
				"reference_system": "Sol", "include_fleet_carriers": true, "include_settlements": true,
				"material_trader":   repeated(search.TraderRaw, len(search.AllMaterialTraders())),
				"technology_broker": repeated(search.BrokerGuardian, len(search.AllTechBrokers())),
			},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"allow more kinds of material_trader", "allow more kinds of technology_broker"},
			notHint:  []string{"no filter left to widen", "services", "include_fleet_carriers", "include_settlements"},
		},
		{
			name: "every_kind_allowed",
			args: map[string]any{
				"reference_system": "Sol", "include_fleet_carriers": true, "include_settlements": true,
				"material_trader":   strs(search.AllMaterialTraders()),
				"technology_broker": strs(search.AllTechBrokers()),
			},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"No station matched", "no filter left to widen"},
			notHint:  []string{"material_trader", "technology_broker"},
		},
		{
			name: "one_material_trader",
			args: map[string]any{
				"reference_system": "Sol", "include_fleet_carriers": true, "include_settlements": true,
				"material_trader": []string{"encoded"},
			},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"allow more kinds of material_trader"},
			notHint:  []string{"technology_broker", "services", "large_pad_only", "location", "max_distance_ly", "max_arrival_ls"},
		},
		{
			// Any location and a false large_pad_only are not filters, so
			// there is nothing in them to widen.
			name: "defaults_given_are_not_filters",
			args: map[string]any{
				"reference_system": "Sol", "include_fleet_carriers": true, "include_settlements": true,
				"location": "any", "large_pad_only": false,
			},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"No station matched", "no filter left to widen"},
			notHint:  []string{"location", "large_pad_only"},
		},
		{
			// Each switch that is off is something to turn on, one by one.
			name:     "carriers_left_out",
			args:     map[string]any{"reference_system": "Sol", "include_settlements": true},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"set include_fleet_carriers to true"},
			notHint:  []string{"include_settlements", "no filter left to widen"},
		},
		{
			name:     "settlements_left_out",
			args:     map[string]any{"reference_system": "Sol", "include_fleet_carriers": true},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"set include_settlements to true"},
			notHint:  []string{"include_fleet_carriers", "no filter left to widen"},
		},
		{
			name:     "planetary_only",
			args:     map[string]any{"reference_system": "Sol", "include_fleet_carriers": true, "include_settlements": true, "location": "planetary"},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Limit: search.DefaultLimit},
			wantHint: []string{"set location to any"},
			notHint:  []string{"large_pad_only", "no filter left to widen"},
		},
		{
			name:     "page_past_the_end",
			args:     map[string]any{"reference_system": "Sol", "page": 5},
			page:     search.StationPage{Reference: search.System{Name: "Sol"}, Total: 12, Page: 5, Limit: search.DefaultLimit},
			wantHint: []string{"Page 5 is past the end", "12 stations", "pages 0 to 1"},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{page: c.page}, fixedNow)
			res := call(t, cs, c.args)
			text, got := mcptest.Answer(t, res) // not an error, and it passed the output schema

			// A nil slice would encode as null and still pass the schema.
			if !strings.Contains(text, `"stations":[]`) {
				t.Errorf("result text has no empty stations list:\n%s", text)
			}
			if _, ok := got["next_page"]; ok {
				t.Errorf("next_page = %v, want it absent", got["next_page"])
			}
			hint, _ := got["hint"].(string)
			if hint == "" {
				t.Fatalf("no hint in %s", text)
			}
			for _, w := range c.wantHint {
				if !strings.Contains(hint, w) {
					t.Errorf("hint %q does not mention %q", hint, w)
				}
			}
			for _, w := range c.notHint {
				if strings.Contains(hint, w) {
					t.Errorf("hint %q mentions %q, which the search did not use", hint, w)
				}
			}
			if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["outcome"] != "ok" {
				t.Errorf("log lines = %v, want one with outcome ok", recs)
			}
		})
	}
}

func TestErrorWording(t *testing.T) {
	cases := []struct {
		name      string
		tool      string         // "" means find_stations
		args      map[string]any // nil means reference_system Sol
		err       error
		want      string
		wantLevel string // the call's log level
		wantLog   string // the error attribute of the log line; "" for none
		notInLog  []string
	}{
		{
			name: "invalid_query",
			// The SDK checks the schema first, and a blank system name now
			// means the player's system, so no call of find_stations makes
			// a query the domain refuses: the searcher reports one.
			err:       &search.InvalidQueryError{Field: "ReferenceSystem", Problem: search.ProblemMissing, Value: "   "},
			want:      `The argument reference_system has the value "   ", which is empty, and a value is required. Give it a value and call again.`,
			wantLevel: "INFO",
		},
		{
			name: "unknown_system",
			err: &search.UnknownSystemError{Field: "ReferenceSystem", Name: "Sool", Candidates: []string{
				"Sol", "Solati", "Sollaro", "Solong", "Solarya", "Solocates"}},
			want: `No system is named exactly "Sool". Spansh offered these names instead: "Sol", "Solati", "Sollaro", "Solong", "Solarya". ` +
				`If one of them is the system the user meant, call again with it as reference_system; otherwise check the spelling with the user.`,
			wantLevel: "INFO",
		},
		{
			name: "unknown_system_no_candidates",
			err:  &search.UnknownSystemError{Field: "ReferenceSystem", Name: "Qwxzzy"},
			want: `No system is named exactly "Qwxzzy", and Spansh offered no similar names. ` +
				`Check the spelling of reference_system with the user and call again.`,
			wantLevel: "INFO",
		},
		{
			name: "invalid_market_query",
			tool: findCommodityMarkets,
			// A blank commodity passes the schema and is the domain's to
			// reject; the wording names the tool's property, not the field.
			args:      marketArgs(map[string]any{"commodity": "  "}),
			want:      `The argument commodity has the value "  ", which is empty, and a value is required. Give it a value and call again.`,
			wantLevel: "INFO",
		},
		{
			name: "unknown_name",
			tool: findCommodityMarkets,
			args: marketArgs(map[string]any{"commodity": "Tritum"}),
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabCommodity, Name: "Tritum",
				Suggestions: []string{"Tritium", "Titanium", "Thorium", "Thallium", "Tantalum", "Taaffeite"},
				Listed:      []string{"Taaffeite", "Tantalum", "Thallium", "Thorium", "Titanium", "Tritium"}, ListSize: 6}),
			want: `No commodity is named "Tritum". Its closest names are: "Tritium", "Titanium", "Thorium", "Thallium", "Tantalum". ` +
				closeMeansText + ` Every commodity Spansh lists, 6 names: "Taaffeite", "Tantalum", "Thallium", "Thorium", "Titanium", "Tritium". ` +
				refusalEndOne,
			wantLevel: "INFO",
		},
		{
			name: "unknown_name_no_suggestions",
			tool: findCommodityMarkets,
			args: marketArgs(map[string]any{"commodity": "Qwxzzy"}),
			err: refused(&search.UnknownNameError{Vocabulary: search.VocabCommodity, Name: "Qwxzzy",
				Listed: []string{"Gold", "Silver"}, ListSize: 2}),
			want: `No commodity is named "Qwxzzy", and no name Spansh lists is close to it. ` + closeMeansText +
				` Every commodity Spansh lists, 2 names: "Gold", "Silver". ` + refusalEndOne,
			wantLevel: "INFO",
		},
		{
			name:      "source_unavailable",
			err:       &search.SourceUnavailableError{Source: "spansh", RetryLater: true, Err: errors.New("HTTP status 503")},
			want:      "Spansh could not be reached, or is limiting requests, so the search did not run. Try again shortly.",
			wantLevel: "INFO",
		},
		{
			name:      "source_unavailable_too_large",
			err:       &search.SourceUnavailableError{Source: "spansh", RetryLater: false, Err: errors.New("response larger than 16777216 bytes")},
			want:      "Spansh's answer to this search was too large to read, so nothing is shown. Narrow the search or ask for a smaller limit, and call again.",
			wantLevel: "INFO",
		},
		{
			name: "source_contract",
			err: &search.SourceContractError{Source: "spansh", Detail: "the system lookup answer does not decode",
				Err: errors.New("upstream: https://spansh.co.uk/api/systems/field_values/system_names?q=Sol: response does not decode")},
			want: "Spansh returned something that does not match the search, so nothing is shown. " +
				"Its search format may have changed. The details are in the server's log; tell the user, so they can check it.",
			wantLevel: "WARN",
			wantLog:   "spansh broke its contract: the system lookup answer does not decode",
			notInLog:  []string{"q=Sol", "upstream:"},
		},
		{
			name:      "source_contract_caught_by_verification",
			err:       fmt.Errorf("searching: %w", &search.SourceContractError{Detail: `row 2 (market 1, "X"): is a fleet carrier, which the query left out`}),
			want:      "Spansh returned something that does not match the search, so nothing is shown. Its search format may have changed. The details are in the server's log; tell the user, so they can check it.",
			wantLevel: "WARN",
			wantLog:   `source broke its contract: row 2 (market 1, "X"): is a fleet carrier, which the query left out`,
		},
		{
			name:      "unexpected",
			err:       errors.New("search: no order check for the sort \"price\""),
			want:      toolkit.GenericFailure,
			wantLevel: "ERROR",
			wantLog:   "search: no order check for the sort \"price\"",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
			args := c.args
			if args == nil {
				args = map[string]any{"reference_system": "Sol"}
			}
			tool := c.tool
			if tool == "" {
				tool = findStations
			}
			res := callTool(t, cs, tool, args)
			if !res.IsError {
				t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
			}
			if got := mcptest.OnlyText(t, res); got != c.want {
				t.Errorf("text = %q\nwant   %q", got, c.want)
			}
			if res.StructuredContent != nil {
				t.Errorf("an error result has structured content: %v", res.StructuredContent)
			}

			recs := logs.ToolCalls(t)
			if len(recs) != 1 {
				t.Fatalf("got %d log lines, want 1:\n%s", len(recs), logs.String())
			}
			r := recs[0]
			if r["outcome"] != "error" || r["level"] != c.wantLevel {
				t.Errorf("log line outcome, level = %v, %v; want error, %s", r["outcome"], r["level"], c.wantLevel)
			}
			gotLog, has := r["error"]
			switch {
			case c.wantLog == "" && has:
				t.Errorf("log line has error %q, want none", gotLog)
			case c.wantLog != "" && gotLog != c.wantLog:
				t.Errorf("log line error = %q, want %q", gotLog, c.wantLog)
			}
			for _, s := range c.notInLog {
				if strings.Contains(logs.String(), s) {
					t.Errorf("the log holds %q:\n%s", s, logs.String())
				}
			}
		})
	}
}

func TestSchemaComesFromDomain(t *testing.T) {
	t.Run("find_stations", func(t *testing.T) {
		cs, _ := connect(t, &fakeSearcher{page: solPage()}, fixedNow)
		schema := viewOf(t, listedTool(t, cs).InputSchema)
		props := schema.Properties
		zero := search.StationQuery{}

		// reference_system is optional: left out, the search starts from
		// the player's system.
		if len(schema.Required) != 0 {
			t.Errorf("required = %v, want none", schema.Required)
		}
		enums := map[string][]any{
			"services":               anyStrings(search.AllStationServices()),
			"material_trader":        anyStrings(search.AllMaterialTraders()),
			"technology_broker":      anyStrings(search.AllTechBrokers()),
			"government":             anyStrings(search.AllGovernments()),
			"allegiance":             anyStrings(search.AllStationAllegiances()),
			"station_types":          anyStrings(search.AllStationTypes()),
			"carrier_docking_access": anyStrings(search.AllCarrierDockingAccesses()),
		}
		for name, want := range enums {
			p := props[name]
			if p.Items == nil || !reflect.DeepEqual(p.Items.Enum, want) {
				t.Errorf("%s items = %+v, want enum %v", name, p.Items, want)
			}
		}
		loc := props["location"]
		if !reflect.DeepEqual(loc.Enum, anyStrings(search.AllStationLocations())) {
			t.Errorf("location enum = %v, want %v", loc.Enum, search.AllStationLocations())
		}
		if loc.Default != string(search.LocationAny) {
			t.Errorf("location default = %v, want %q", loc.Default, search.LocationAny)
		}

		limit := props["limit"]
		if limit.Maximum == nil || *limit.Maximum != search.MaxLimit {
			t.Errorf("limit maximum = %v, want %d", limit.Maximum, search.MaxLimit)
		}
		if limit.Minimum == nil || *limit.Minimum != 1 {
			t.Errorf("limit minimum = %v, want 1", limit.Minimum)
		}
		if limit.Default != float64(search.DefaultLimit) {
			t.Errorf("limit default = %v, want %d", limit.Default, search.DefaultLimit)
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
		for _, name := range []string{"max_distance_ly", "max_arrival_ls"} {
			if m := props[name].ExclusiveMinimum; m == nil || *m != 0 {
				t.Errorf("%s exclusiveMinimum = %v, want 0", name, m)
			}
		}

		// find_stations asks no market question, so its query has no market
		// part. Every StationQuery field such a query uses has a property;
		// nothing else does. Market and MaxAgeDays belong to market queries.
		for _, name := range []string{"station_name", "controlling_faction", "body_name", "prohibited_commodity", "updated_after", "sort_name"} {
			if n := props[name]; n.Type != "string" || n.Enum != nil || n.Default != nil {
				t.Errorf("%s = %+v, want a free string with no default", name, n)
			}
		}
		wantProps := append([]string{"reference_system", "max_distance_ly", "reference_system_only",
			"large_pad_only", "max_arrival_ls", "location", "include_fleet_carriers",
			"include_settlements", "limit", "page", "sort_by", "sort_direction", "sort_name"}, stationFilterNames()...)
		if len(props) != len(wantProps) {
			t.Errorf("input has %d properties, want %d: %v", len(props), len(wantProps), props)
		}
		for _, name := range wantProps {
			if _, ok := props[name]; !ok {
				t.Errorf("input has no property %q", name)
			}
		}
		// Two orders need a market part, so Normalize refuses them here.
		// sort_by offers every order a query with no market part accepts, and
		// no other.
		var accepted []search.StationSort
		for _, s := range search.AllStationSorts() {
			order := search.SortOrder[search.StationSort]{By: s, Direction: search.SortAscending}
			if s.NameVocabulary() != "" {
				order.Name = "Refinery"
			}
			if _, err := (search.StationQuery{ReferenceSystem: "Sol", Sort: order}).Normalize(); err == nil {
				accepted = append(accepted, s)
			}
		}
		if len(accepted) != 43 || !reflect.DeepEqual(props["sort_by"].Enum, anyStrings(accepted)) {
			t.Errorf("sort_by offers %v, and a query with no market part accepts these %d orders: %v", props["sort_by"].Enum, len(accepted), accepted)
		}
	})
	t.Run("find_commodity_markets", testMarketSchemaComesFromDomain)
	t.Run("station_market", testStationMarketSchemaComesFromDomain)
	t.Run("find_ships_and_modules", testShipsSchemaComesFromDomain)
	t.Run("find_bodies", testBodiesSchemaComesFromDomain)
	t.Run("find_systems", testSystemsSchemaComesFromDomain)
	t.Run("find_stars", testStarsSchemaComesFromDomain)
	t.Run("system_distance", testDistanceSchemaComesFromDomain)
	t.Run("system_factions", testSystemFactionsSchemaComesFromDomain)
	t.Run("plan_route", testRouteSchemaComesFromDomain)
}

func TestDescriptionRules(t *testing.T) {
	t.Run("find_stations", func(t *testing.T) {
		cs, _ := connectWithPlayer(t, &fakeSearcher{page: solPage()}, fixedNow, atHome().system)
		tool := listedTool(t, cs)
		d := tool.Description

		if len(d) >= 4000 {
			t.Errorf("description is %d characters, want under 4000", len(d))
		}
		if !strings.HasPrefix(d, "Finds Elite Dangerous stations") {
			t.Errorf("description does not start with what the tool finds: %q", d)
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
			"reported by players", "updated_at", "age_hours", // the data's age
			"reference_system may be left out", "sent to spansh", // where a search starts
		} {
			if !strings.Contains(strings.ToLower(body), want) {
				t.Errorf("description does not say %q", want)
			}
		}

		// Three examples, one call per line, each accepted by the tool; what
		// the second asks for is TestFindStationsDescriptionNamesAStation's.
		// The first two name reference_system; the third names none, and
		// starts from the player's system.
		lines := strings.Split(examples, "\nExample: ")
		if len(lines) != 3 {
			t.Fatalf("description has %d examples, want 3: %q", len(lines), examples)
		}
		for i, line := range lines {
			var args map[string]any
			if err := json.Unmarshal([]byte(line), &args); err != nil {
				t.Fatalf("example %d is not a JSON object: %v: %q", i, err, line)
			}
			if _, ok := args["reference_system"]; ok != (i < 2) {
				t.Errorf("example %d names reference_system %t, want %t: %q", i, ok, i < 2, line)
			}
			mcptest.Answer(t, call(t, cs, args))
		}
	})
	t.Run("find_commodity_markets", testMarketDescriptionRules)
	t.Run("station_market", testStationMarketDescriptionRules)
	t.Run("find_ships_and_modules", testShipsDescriptionRules)
	t.Run("find_bodies", testBodiesDescriptionRules)
	t.Run("find_systems", testSystemsDescriptionRules)
	t.Run("find_stars", testStarsDescriptionRules)
	t.Run("system_distance", testDistanceDescriptionRules)
	t.Run("system_factions", testSystemFactionsDescriptionRules)
	t.Run("plan_route", testRouteDescriptionRules)
}

func TestLargestAnswerFitsBudget(t *testing.T) {
	t.Run("find_stations", func(t *testing.T) {
		text, _ := largestStationsAnswer(t)
		t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
		if len(text) > toolkit.ResultBudgetChars {
			t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
		}
	})
	t.Run("find_commodity_markets", testMarketLargestAnswerFitsBudget)
	t.Run("find_commodity_markets_rare_goods", testMarketRareGoodsLargestAnswerFitsBudget)
	t.Run("station_market", testStationMarketLargestAnswerFitsBudget)
	t.Run("find_ships_and_modules", testShipsLargestAnswerFitsBudget)
	t.Run("find_bodies", testBodiesLargestAnswerFitsBudget)
	t.Run("find_systems", testSystemsLargestAnswerFitsBudget)
	t.Run("find_stars", testStarsLargestAnswerFitsBudget)
	t.Run("system_distance", testDistanceLargestAnswerFitsBudget)
	t.Run("system_factions", testSystemFactionsLargestAnswerFitsBudget)
	t.Run("plan_route", testRouteLargestAnswerFitsBudget)
}

// largestStationsAnswer returns the text and the decoded answer of the
// largest answer find_stations can give: the most rows, every service, the
// widest government and allegiance and a body on every row, a fleet carrier of
// the widest docking access on every row, the three covered filters in the
// call with a note of each at its bound, carrier_docking_access in the call
// with the page's counts, a sort_value and every visit figure on every row,
// every number at its widest, and names longer than any in the game. The longest names in
// the game are under 40 characters; these are longer, so the bound holds
// with room to spare. It fails the test when the answer lacks any of these.
func largestStationsAnswer(t *testing.T) (string, map[string]any) {
	t.Helper()
	long := strings.Repeat("W", 60)
	p := search.StationPage{
		Reference: search.System{Name: long},
		Total:     999999, TotalIsCapped: true, Page: 999, Limit: search.MaxLimit,
		Unmapped: stationNotesAtTheBound(), CarrierScan: fullScan(),
	}
	for i := range search.MaxLimit {
		p.Stations = append(p.Stations, atItsWidest(search.Station{
			Name: long, Type: long, Class: search.ClassFleetCarrier, SystemName: long,
			DistanceLY: 12345.67 + float64(i), ArrivalLS: 9999999, Planetary: true, LargestPad: search.PadUnknown,
			Services:             search.AllStationServices(),
			CarrierDockingAccess: widestDockingAccess(),
			ControllingFaction:   long, Body: long,
			UpdatedAt: fixedNow.Add(-99999 * time.Hour),
		}))
	}
	cs, _ := connect(t, &fakeSearcher{page: p}, fixedNow)
	text, got := mcptest.Answer(t, call(t, cs, withEveryRowProperty(map[string]any{
		"reference_system": long, "limit": search.MaxLimit, "include_fleet_carriers": true,
		"carrier_docking_access": []string{string(widestDockingAccess())},
	})))
	rows, _ := got["stations"].([]any)
	if len(rows) != search.MaxLimit {
		t.Fatalf("answer has %d rows, want %d", len(rows), search.MaxLimit)
	}
	for _, key := range []string{"government", "allegiance", "body"} {
		if _, ok := rows[0].(map[string]any)[key]; !ok {
			t.Fatalf("a row has no %s: %v", key, rows[0])
		}
	}
	rowsAreAtTheirWidest(t, rows)
	return text, got
}

// widestGovernment returns the government whose value is the longest, as an
// answer writes it.
func widestGovernment() search.Government {
	var widest search.Government
	for _, g := range search.AllGovernments() {
		if len(g) > len(widest) {
			widest = g
		}
	}
	return widest
}

// stationNotesAtTheBound returns a note at its bound for each covered filter
// of a station search, in the order the source keeps.
func stationNotesAtTheBound() []search.UnmappedNote {
	return []search.UnmappedNote{
		notesAtTheBound("Governments", "government"),
		notesAtTheBound("MaterialTraders", "material_trader"),
		notesAtTheBound("TechBrokers", "technology_broker"),
	}
}

// withCoveredFilters returns args with a value for each covered filter of a
// station search, the call stationNotesAtTheBound's notes are of.
func withCoveredFilters(args map[string]any) map[string]any {
	args["government"] = []string{string(widestGovernment())}
	args["material_trader"] = []string{string(search.TraderManufactured)}
	args["technology_broker"] = []string{string(search.BrokerGuardian)}
	return args
}

// atItsWidest returns st with what a row shows for a filter or an order of the
// shared ones at its widest: a government, an allegiance, a trader and a broker,
// every visit figure, and a name to sort by.
func atItsWidest(st search.Station) search.Station {
	st.Government, st.Allegiance = widestGovernment(), widestAllegiance()
	st.MaterialTrader, st.TechBroker = search.TraderManufactured, search.BrokerGuardian
	st.SortValue = search.SortWord(longName)
	for _, f := range search.AllVisitFigures() {
		v := search.VisitCount{Figure: f, Value: 999999999}
		if !f.IsCount() {
			v.Value = 9999999.99
		}
		st.Visits = append(st.Visits, v)
	}
	return st
}

// withEveryRowProperty returns args with what makes a row of any of the three
// station searches show everything a filter or an order of the shared ones
// can: the covered filters and the two others a row of the market and the ship
// search shows the match of, a limit on every visit figure, and an order.
func withEveryRowProperty(args map[string]any) map[string]any {
	args = withCoveredFilters(args)
	args["allegiance"] = []string{string(widestAllegiance())}
	args["updated_after"] = "2026-12-09"
	var limits []any
	for _, f := range search.AllVisitFigures() {
		limits = append(limits, map[string]any{"figure": string(f), "min": 0})
	}
	args["visits"] = limits
	args["sort_by"], args["sort_direction"] = "name", "descending"
	return args
}

// rowsAreAtTheirWidest fails the test when a row of a largest answer lacks what
// atItsWidest gives it, since the budget would then be measured without it.
func rowsAreAtTheirWidest(t *testing.T, rows []any) {
	t.Helper()
	for i, r := range rows {
		row, _ := r.(map[string]any)
		visits, _ := row["visits"].([]any)
		if row["sort_value"] != longName || len(visits) != len(search.AllVisitFigures()) {
			t.Fatalf("row %d has the sort_value %v and %d visit figures, want a name of %d characters and %d",
				i, row["sort_value"], len(visits), len(longName), len(search.AllVisitFigures()))
		}
		for _, key := range []string{"government", "allegiance", "material_trader", "technology_broker", "updated_at"} {
			if _, ok := row[key]; !ok {
				t.Fatalf("row %d has no %s: %v", i, key, row)
			}
		}
	}
}

// notesAtTheBound returns a note of the list of field at the bound Service
// keeps it to: the most values, each of the most characters, and the widest
// count of the values left out.
func notesAtTheBound(field, list string) search.UnmappedNote {
	n := search.UnmappedNote{Field: field, List: list, Omitted: 999999}
	for i := range search.MaxUnmappedValues {
		n.Values = append(n.Values, fmt.Sprintf("%d%s", i, strings.Repeat("W", search.MaxUnmappedValueChars-1)))
	}
	return n
}

// TestFindStationsByName checks station_name: it reaches the query as the
// caller wrote it, an empty answer suggests leaving it out, and a name the
// source's lookup does not offer gets error text that says "station" and
// lists the lookup's names. Made-up stations here start with Example.
// TestStationNameTextSaysEverySpelling checks that the description of
// station_name says that every spelling of a name is searched, and still
// promises a match that ignores case and the closest names for an unknown
// one.
func TestStationNameTextSaysEverySpelling(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	d, ok := propertyDescription(t, listedToolNamed(t, cs, findStations), "station_name")
	if !ok {
		t.Fatal("find_stations has no station_name")
	}
	for _, want := range []string{"ignoring case", "more than one spelling", "every spelling is searched", "closest names", stationNameKinds} {
		if !strings.Contains(d, want) {
			t.Errorf("the description of station_name lacks %q: %q", want, d)
		}
	}
}

func TestFindStationsByName(t *testing.T) {
	t.Run("query", func(t *testing.T) {
		for _, c := range []struct {
			args map[string]any
			want string
		}{
			// The tool passes the caller's text on; the service resolves it.
			{map[string]any{"reference_system": "Shinrarta Dezhra", "station_name": "jameson memorial"}, "jameson memorial"},
			{map[string]any{"reference_system": "Shinrarta Dezhra"}, ""},
		} {
			fake := &fakeSearcher{page: solPage()}
			cs, _ := connect(t, fake, fixedNow)
			mcptest.Answer(t, call(t, cs, c.args))
			if got := fake.lastQuery(t).StationName; got != c.want {
				t.Errorf("with %v StationName = %q, want %q", c.args, got, c.want)
			}
			// The spellings are the service's to find, never the tool's.
			if got := fake.lastQuery(t).StationSpellings; got != nil {
				t.Errorf("with %v StationSpellings = %q, want none", c.args, got)
			}
		}
	})

	t.Run("zero_results_hint", func(t *testing.T) {
		empty := search.StationPage{Reference: search.System{Name: "Shinrarta Dezhra"}, Limit: search.DefaultLimit}
		for _, c := range []struct {
			name    string
			station string
			want    bool // whether the hint suggests leaving station_name out
		}{
			{"named", "Example Station", true},
			// A blank name means any station, so there is nothing to leave out.
			{"blank", "   ", false},
		} {
			t.Run(c.name, func(t *testing.T) {
				cs, _ := connect(t, &fakeSearcher{page: empty}, fixedNow)
				_, got := mcptest.Answer(t, call(t, cs, map[string]any{
					"reference_system": "Shinrarta Dezhra", "station_name": c.station,
				}))
				hint, _ := got["hint"].(string)
				if has := strings.Contains(hint, "leave station_name out"); has != c.want {
					t.Errorf("hint %q suggests leaving station_name out: %t, want %t", hint, has, c.want)
				}
				// The hints that were there before stay.
				if !strings.Contains(hint, "set include_fleet_carriers to true") || !strings.Contains(hint, "set include_settlements to true") {
					t.Errorf("hint %q no longer tells of fleet carriers and settlements", hint)
				}
			})
		}
	})

	t.Run("unknown_name_wording", func(t *testing.T) {
		for _, c := range []struct {
			name string
			err  error
			want string
		}{
			{
				name: "suggestions",
				err: &search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Jameson Memorail",
					Suggestions: []string{"Jameson Memorial", "Example Memorial", "Example Station"}},
				want: `No station is named "Jameson Memorail". The closest names Spansh lists are: "Jameson Memorial", "Example Memorial", "Example Station". ` +
					`If one of them is what the user meant, call again with that name; otherwise check the name with the user.`,
			},
			{
				name: "no_suggestions",
				err:  &search.UnknownNameError{Vocabulary: search.VocabStation, Name: "Qwxzzy"},
				want: `No station is named "Qwxzzy", and Spansh lists no similar names. Check the name with the user and call again.`,
			},
		} {
			t.Run(c.name, func(t *testing.T) {
				cs, logs := connect(t, &fakeSearcher{err: c.err}, fixedNow)
				res := call(t, cs, map[string]any{"reference_system": "Shinrarta Dezhra", "station_name": c.err.(*search.UnknownNameError).Name})
				if !res.IsError {
					t.Fatalf("result is not an error: %s", mcptest.OnlyText(t, res))
				}
				if got := mcptest.OnlyText(t, res); got != c.want {
					t.Errorf("text = %q\nwant   %q", got, c.want)
				}
				if recs := logs.ToolCalls(t); len(recs) != 1 || recs[0]["level"] != "INFO" {
					t.Errorf("log lines = %v, want one at info level", recs)
				}
			})
		}
	})
}

// TestStationTextsAfterTheUpdate checks what the find_stations description
// says of the services the game's update 4.5.0.0 removed and added, that it
// names the removed service in English and never as a value, that it claims
// no Record Cleaner in every criminal system, and that the schema offers
// record_cleaner and not the removed service.
func TestStationTextsAfterTheUpdate(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{page: solPage()}, fixedNow)
	tool := listedTool(t, cs)
	d := tool.Description

	removed := sentenceStarting(t, d, "The game's update 4.5.0.0")
	for _, want := range []string{"of December 2026", "removed Interstellar Factors", "no service of that name can be asked for"} {
		if !strings.Contains(removed, want) {
			t.Errorf("the sentence on the removed service does not say %q: %q", want, removed)
		}
	}
	cleaner := sentenceStarting(t, d, "record_cleaner is")
	for _, want := range []string{
		"the Record Cleaner", "clears the most serious bounties", "a ship's notoriety",
		"found only in some systems of medium or high criminal security",
	} {
		if !strings.Contains(cleaner, want) {
			t.Errorf("the sentence on record_cleaner does not say %q: %q", want, cleaner)
		}
	}
	if strings.Contains(d, "interstellar_factors") {
		t.Errorf("the description names the removed service as a value: %q", d)
	}
	for _, unwanted := range []string{"every criminal", "all criminal", "every system", "every inhabited", "all inhabited"} {
		if strings.Contains(strings.ToLower(d), unwanted) {
			t.Errorf("the description says %q: %q", unwanted, d)
		}
	}

	services, ok := viewOf(t, tool.InputSchema).Properties["services"]
	if !ok || services.Items == nil {
		t.Fatal("the schema has no list of services")
	}
	enum := services.Items.Enum
	if !slices.Contains(enum, any(string(search.ServiceRecordCleaner))) || slices.Contains(enum, any("interstellar_factors")) {
		t.Errorf("services offers %v, want record_cleaner and no interstellar_factors", enum)
	}
}

// TestFindStationsDescriptionNamesAStation checks what the find_stations
// description says of station_name, and that its second example finds a
// station by name inside one system, as a call the tool accepts.
func TestFindStationsDescriptionNamesAStation(t *testing.T) {
	fake := &fakeSearcher{page: solPage()}
	cs, _ := connect(t, fake, fixedNow)
	d := listedTool(t, cs).Description

	s := sentenceStarting(t, d, "station_name finds a station")
	for _, want := range []string{"by its name", "to see its services",
		"a fleet carrier is found by name only with include_fleet_carriers true", "a settlement only with include_settlements true"} {
		if !strings.Contains(s, want) {
			t.Errorf("the sentence on station_name does not say %q: %q", want, s)
		}
	}

	_, examples, _ := strings.Cut(d, "\nExample: ")
	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 3 {
		t.Fatalf("description has %d examples, want 3: %q", len(lines), examples)
	}
	var args map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &args); err != nil {
		t.Fatalf("the second example is not a JSON object: %v: %q", err, lines[1])
	}
	mcptest.Answer(t, call(t, cs, args))
	q := fake.lastQuery(t)
	if q.StationName != "Jameson Memorial" || q.ReferenceSystem != "Shinrarta Dezhra" || !q.ReferenceSystemOnly {
		t.Errorf("the second example asks for station %q in %q with ReferenceSystemOnly %t; want Jameson Memorial in Shinrarta Dezhra, true",
			q.StationName, q.ReferenceSystem, q.ReferenceSystemOnly)
	}
}

func TestRegisterChecksItsArguments(t *testing.T) {
	s := mcp.NewServer(&mcp.Implementation{Name: "searchtools-test", Version: "v0.0.0"}, nil)
	if err := searchtools.Register(nil, &fakeSearcher{}, nil, searchtools.Journal{DirFlag: journalDirFlag}, nil); err == nil {
		t.Error("Register accepted a nil server")
	}
	if err := searchtools.Register(s, nil, nil, searchtools.Journal{DirFlag: journalDirFlag}, nil); err == nil {
		t.Error("Register accepted a nil searcher")
	}
}

func TestNilClockIsTimeNow(t *testing.T) {
	p := solPage()
	p.Stations[0].UpdatedAt = time.Now().Add(-5*time.Hour - 30*time.Minute)
	s := mcp.NewServer(&mcp.Implementation{Name: "searchtools-test", Version: "v0.0.0"}, nil)
	if err := searchtools.Register(s, &fakeSearcher{page: p}, nil, searchtools.Journal{DirFlag: journalDirFlag}, nil); err != nil {
		t.Fatalf("Register: %v", err)
	}
	cs := mcptest.Connect(t, s, mcptest.Newest)
	_, got := mcptest.Answer(t, call(t, cs, map[string]any{"reference_system": "Sol"}))
	row := got["stations"].([]any)[0].(map[string]any)
	if row["age_hours"] != 5.0 {
		t.Errorf("age_hours = %v, want 5 on the real clock", row["age_hours"])
	}
}
