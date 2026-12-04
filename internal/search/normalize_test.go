package search_test

import (
	"errors"
	"math"
	"reflect"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

func TestNormalizeDefaults(t *testing.T) {
	tests := []struct {
		name string
		in   search.StationQuery
		want search.StationQuery
	}{
		{
			name: "bare query",
			in:   search.StationQuery{ReferenceSystem: "Sol"},
			want: search.StationQuery{
				ReferenceSystem: "Sol",
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "reference system trimmed",
			in:   search.StationQuery{ReferenceSystem: "  Shinrarta Dezhra \t"},
			want: search.StationQuery{
				ReferenceSystem: "Shinrarta Dezhra",
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "given values kept",
			in: search.StationQuery{
				ReferenceSystem:      "Deciat",
				MaxDistanceLY:        200,
				Services:             []search.StationService{search.ServiceInterstellarFactors, search.ServiceBlackMarket},
				MaterialTraders:      []search.MaterialTrader{search.TraderRaw},
				TechBrokers:          []search.TechBroker{search.BrokerGuardian, search.BrokerHuman},
				LargePadOnly:         true,
				MaxArrivalLS:         5000,
				Location:             search.LocationPlanetary,
				IncludeFleetCarriers: true,
				IncludeSettlements:   true,
				Sort:                 search.SortDistance,
				Limit:                search.MaxLimit,
				Page:                 3,
			},
			want: search.StationQuery{
				ReferenceSystem:      "Deciat",
				MaxDistanceLY:        200,
				Services:             []search.StationService{search.ServiceInterstellarFactors, search.ServiceBlackMarket},
				MaterialTraders:      []search.MaterialTrader{search.TraderRaw},
				TechBrokers:          []search.TechBroker{search.BrokerGuardian, search.BrokerHuman},
				LargePadOnly:         true,
				MaxArrivalLS:         5000,
				Location:             search.LocationPlanetary,
				IncludeFleetCarriers: true,
				IncludeSettlements:   true,
				Sort:                 search.SortDistance,
				Limit:                search.MaxLimit,
				Page:                 3,
			},
		},
		{
			name: "repeats dropped, first order kept",
			in: search.StationQuery{
				ReferenceSystem: "Lave",
				Services: []search.StationService{
					search.ServiceRepair, search.ServiceRefuel, search.ServiceRepair,
				},
				MaterialTraders: []search.MaterialTrader{search.TraderEncoded, search.TraderEncoded},
				TechBrokers:     []search.TechBroker{search.BrokerHuman, search.BrokerHuman},
			},
			want: search.StationQuery{
				ReferenceSystem: "Lave",
				Services:        []search.StationService{search.ServiceRepair, search.ServiceRefuel},
				MaterialTraders: []search.MaterialTrader{search.TraderEncoded},
				TechBrokers:     []search.TechBroker{search.BrokerHuman},
				Location:        search.LocationAny,
				Sort:            search.SortDistance,
				Limit:           search.DefaultLimit,
			},
		},
		{
			name: "classes left out by default",
			in:   search.StationQuery{ReferenceSystem: "Achenar", Limit: 1},
			want: search.StationQuery{
				ReferenceSystem:      "Achenar",
				Location:             search.LocationAny,
				Sort:                 search.SortDistance,
				Limit:                1,
				IncludeFleetCarriers: false,
				IncludeSettlements:   false,
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			if err != nil {
				t.Fatalf("Normalize: %v", err)
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Normalize =\n%+v\nwant\n%+v", got, tc.want)
			}
			again, err := got.Normalize()
			if err != nil || !reflect.DeepEqual(again, got) {
				t.Errorf("Normalize is not idempotent: %+v, %v", again, err)
			}
		})
	}
}

func TestNormalizeDoesNotChangeItsInput(t *testing.T) {
	services := []search.StationService{search.ServiceRepair, search.ServiceRepair, search.ServiceRefuel}
	q := search.StationQuery{ReferenceSystem: " Sol ", Services: services}
	if _, err := q.Normalize(); err != nil {
		t.Fatal(err)
	}
	if q.ReferenceSystem != " Sol " || q.Limit != 0 || q.Location != "" || q.Sort != "" {
		t.Errorf("query changed: %+v", q)
	}
	want := []search.StationService{search.ServiceRepair, search.ServiceRepair, search.ServiceRefuel}
	if !reflect.DeepEqual(services, want) {
		t.Errorf("services slice changed: %v", services)
	}
}

func TestNormalizeRejects(t *testing.T) {
	ok := func(mod func(*search.StationQuery)) search.StationQuery {
		q := search.StationQuery{ReferenceSystem: "Sol"}
		mod(&q)
		return q
	}
	tests := []struct {
		name    string
		in      search.StationQuery
		field   string
		problem search.Problem
		value   string
	}{
		{"empty reference system", ok(func(q *search.StationQuery) { q.ReferenceSystem = "" }),
			"ReferenceSystem", search.ProblemMissing, ""},
		{"blank reference system", ok(func(q *search.StationQuery) { q.ReferenceSystem = " \t " }),
			"ReferenceSystem", search.ProblemMissing, " \t "},
		{"negative distance", ok(func(q *search.StationQuery) { q.MaxDistanceLY = -1 }),
			"MaxDistanceLY", search.ProblemNegative, "-1"},
		{"NaN distance", ok(func(q *search.StationQuery) { q.MaxDistanceLY = math.NaN() }),
			"MaxDistanceLY", search.ProblemNotFinite, "NaN"},
		{"infinite distance", ok(func(q *search.StationQuery) { q.MaxDistanceLY = math.Inf(1) }),
			"MaxDistanceLY", search.ProblemNotFinite, "+Inf"},
		{"negative arrival", ok(func(q *search.StationQuery) { q.MaxArrivalLS = -0.5 }),
			"MaxArrivalLS", search.ProblemNegative, "-0.5"},
		{"infinite arrival", ok(func(q *search.StationQuery) { q.MaxArrivalLS = math.Inf(-1) }),
			"MaxArrivalLS", search.ProblemNotFinite, "-Inf"},
		{"unknown service", ok(func(q *search.StationQuery) {
			q.Services = []search.StationService{search.ServiceRefuel, "docking"}
		}), "Services", search.ProblemNotInSet, "docking"},
		{"unknown material trader", ok(func(q *search.StationQuery) {
			q.MaterialTraders = []search.MaterialTrader{"Raw"}
		}), "MaterialTraders", search.ProblemNotInSet, "Raw"},
		{"unknown tech broker", ok(func(q *search.StationQuery) {
			q.TechBrokers = []search.TechBroker{"thargoid"}
		}), "TechBrokers", search.ProblemNotInSet, "thargoid"},
		{"unknown location", ok(func(q *search.StationQuery) { q.Location = "surface" }),
			"Location", search.ProblemNotInSet, "surface"},
		{"unknown sort", ok(func(q *search.StationQuery) { q.Sort = "name" }),
			"Sort", search.ProblemNotInSet, "name"},
		{"negative limit", ok(func(q *search.StationQuery) { q.Limit = -1 }),
			"Limit", search.ProblemNegative, "-1"},
		{"limit above max", ok(func(q *search.StationQuery) { q.Limit = search.MaxLimit + 1 }),
			"Limit", search.ProblemAboveMax, "26"},
		{"negative page", ok(func(q *search.StationQuery) { q.Page = -1 }),
			"Page", search.ProblemNegative, "-1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.in.Normalize()
			var iq *search.InvalidQueryError
			if !errors.As(err, &iq) {
				t.Fatalf("Normalize error = %v, want *InvalidQueryError", err)
			}
			if iq.Field != tc.field || iq.Problem != tc.problem || iq.Value != tc.value {
				t.Errorf("error = %+v, want field %q, problem %q, value %q", *iq, tc.field, tc.problem, tc.value)
			}
			if !reflect.DeepEqual(got, search.StationQuery{}) {
				t.Errorf("Normalize returned a query with its error: %+v", got)
			}
		})
	}
}
