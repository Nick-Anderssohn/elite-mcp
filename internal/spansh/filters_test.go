package spansh

import (
	"context"
	"encoding/json"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// built is a station search request as JSON, split up for checking.
type built struct {
	Filters         map[string]json.RawMessage `json:"filters"`
	Sort            json.RawMessage            `json:"sort"`
	Size            json.RawMessage            `json:"size"`
	Page            json.RawMessage            `json:"page"`
	ReferenceSystem json.RawMessage            `json:"reference_system"`
}

// build normalises q, builds its request against the recorded value lists,
// and returns it as JSON.
func build(t *testing.T, q search.StationQuery) built {
	t.Helper()
	n, err := q.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	req, err := seededClient(t).stationSearch(context.Background(), n)
	if err != nil {
		t.Fatal(err)
	}
	data, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	var b built
	if err := json.Unmarshal(data, &b); err != nil {
		t.Fatal(err)
	}
	return b
}

// filter returns one filter of a built request, or fails the test when it is
// not there.
func (b built) filter(t *testing.T, name string) []byte {
	t.Helper()
	f, ok := b.Filters[name]
	if !ok {
		t.Fatalf("the request has no %q filter; it has %v", name, b.filterNames())
	}
	return f
}

func (b built) filterNames() []string {
	var out []string
	for k := range b.Filters {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// onlyFilters fails the test unless the request has exactly these filters.
func (b built) onlyFilters(t *testing.T, want ...string) {
	t.Helper()
	slices.Sort(want)
	if got := b.filterNames(); !slices.Equal(got, want) {
		t.Errorf("filters = %v, want %v", got, want)
	}
}

// The type allow-lists the recorded type list gives.
const (
	defaultTypes = `{"value":["Asteroid base","Coriolis Starport","Dockable Planet Station","Dodec Starport",` +
		`"Mega ship","Ocellus Starport","Orbis Starport","Outpost","Planetary Construction Depot",` +
		`"Planetary Outpost","Planetary Port","Space Construction Depot","Surface Settlement"]}`
	typesWithCarriers = `{"value":["Asteroid base","Coriolis Starport","Dockable Planet Station","Dodec Starport",` +
		`"Drake-Class Carrier","Mega ship","Ocellus Starport","Orbis Starport","Outpost","Planetary Construction Depot",` +
		`"Planetary Outpost","Planetary Port","Space Construction Depot","Surface Settlement"]}`
	typesWithSettlements = `{"value":["Asteroid base","Coriolis Starport","Dockable Planet Station","Dodec Starport",` +
		`"Mega ship","Ocellus Starport","Orbis Starport","Outpost","Planetary Construction Depot",` +
		`"Planetary Outpost","Planetary Port","Settlement","Space Construction Depot","Surface Settlement"]}`
)

// TestFilterBuilders checks that each row of the filter table is built in
// exactly the shape verified against the live service, one subtest per row,
// and that a number range always carries its comparison.
func TestFilterBuilders(t *testing.T) {
	base := search.StationQuery{ReferenceSystem: "Sol"}

	t.Run("MaxDistanceLY", func(t *testing.T) {
		q := base
		q.MaxDistanceLY = 200
		sameJSON(t, build(t, q).filter(t, "distance"), `{"min":0,"max":200}`)

		q.MaxDistanceLY = 12.5
		sameJSON(t, build(t, q).filter(t, "distance"), `{"min":0,"max":12.5}`)
	})
	t.Run("Services", func(t *testing.T) {
		q := base
		q.Services = []search.StationService{search.ServiceInterstellarFactors}
		sameJSON(t, build(t, q).filter(t, "services"),
			`[{"name":{"value":["Interstellar Factors Contact"]}}]`)

		// One entry per service: two entries means both are required.
		q.Services = []search.StationService{search.ServiceInterstellarFactors, search.ServiceBlackMarket}
		sameJSON(t, build(t, q).filter(t, "services"),
			`[{"name":{"value":["Interstellar Factors Contact"]}},{"name":{"value":["Black Market"]}}]`)
	})
	t.Run("MaterialTraders", func(t *testing.T) {
		q := base
		q.MaterialTraders = []search.MaterialTrader{search.TraderRaw, search.TraderEncoded}
		sameJSON(t, build(t, q).filter(t, "material_trader"), `{"value":["Raw","Encoded"]}`)
	})
	t.Run("TechBrokers", func(t *testing.T) {
		q := base
		q.TechBrokers = []search.TechBroker{search.BrokerGuardian}
		sameJSON(t, build(t, q).filter(t, "technology_broker"), `{"value":["Guardian"]}`)
	})
	t.Run("LargePadOnly", func(t *testing.T) {
		q := base
		q.LargePadOnly = true
		sameJSON(t, build(t, q).filter(t, "has_large_pad"), `{"value":true}`)
	})
	t.Run("MaxArrivalLS", func(t *testing.T) {
		q := base
		q.MaxArrivalLS = 5000
		sameJSON(t, build(t, q).filter(t, "distance_to_arrival"), `{"comparison":"<=>","value":[0,5000]}`)
	})
	t.Run("Location", func(t *testing.T) {
		q := base
		q.Location = search.LocationOrbital
		sameJSON(t, build(t, q).filter(t, "is_planetary"), `{"value":false}`)

		q.Location = search.LocationPlanetary
		sameJSON(t, build(t, q).filter(t, "is_planetary"), `{"value":true}`)

		q.Location = search.LocationAny
		build(t, q).onlyFilters(t, "type")
	})
	t.Run("Type", func(t *testing.T) {
		q := base
		sameJSON(t, build(t, q).filter(t, "type"), defaultTypes)

		q.IncludeFleetCarriers = true
		sameJSON(t, build(t, q).filter(t, "type"), typesWithCarriers)

		q.IncludeFleetCarriers, q.IncludeSettlements = false, true
		sameJSON(t, build(t, q).filter(t, "type"), typesWithSettlements)
	})
	t.Run("Sort", func(t *testing.T) {
		sameJSON(t, build(t, base).Sort, `[{"distance":{"direction":"asc"}}]`)
	})
	t.Run("LimitPageAndReference", func(t *testing.T) {
		q := base
		q.ReferenceSystem, q.Limit, q.Page = "Shinrarta Dezhra", 7, 2
		b := build(t, q)
		sameJSON(t, b.Size, `7`)
		sameJSON(t, b.Page, `2`)
		sameJSON(t, b.ReferenceSystem, `"Shinrarta Dezhra"`)

		// Normalize's default page size is written when the query gives none.
		sameJSON(t, build(t, base).Size, `10`)
		sameJSON(t, build(t, base).Page, `0`)
	})
	t.Run("NoFilterUnlessAsked", func(t *testing.T) {
		build(t, base).onlyFilters(t, "type")
	})
	t.Run("RangeAlwaysCarriesComparison", func(t *testing.T) {
		from := rangeTime(time.Date(2026, 12, 1, 23, 25, 0, 0, time.UTC))
		to := rangeTime(time.Date(2026, 12, 5, 23, 25, 0, 0, time.UTC))
		for _, f := range []any{
			between[float64](0, 5000), rangeFilter[float64]{}, &rangeFilter[float64]{},
			between(from, to), rangeFilter[rangeTime]{}, &rangeFilter[rangeTime]{},
		} {
			data, err := json.Marshal(f)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Comparison *string `json:"comparison"`
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.Comparison == nil || *got.Comparison != "<=>" {
				t.Errorf("%T %s: comparison is missing or not <=>", f, data)
			}
		}
	})
	t.Run("TimeRangeIsUTCToTheSecond", func(t *testing.T) {
		// Times are written as Spansh writes them, in UTC whatever their
		// zone, without a fraction of a second.
		east := time.FixedZone("UTC+2", 2*60*60)
		data, err := json.Marshal(between(
			rangeTime(time.Date(2026, 12, 2, 1, 25, 0, 999, east)),
			rangeTime(time.Date(2026, 12, 5, 23, 25, 7, 0, time.UTC)),
		))
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `{"comparison":"<=>","value":["2026-12-01T23:25:00Z","2026-12-05T23:25:07Z"]}`)
	})
	t.Run("EmptyGroupIsAList", func(t *testing.T) {
		data, err := json.Marshal(anyOf())
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `{"value":[]}`)
	})
}

// TestStationSearchRejectsUnnormalisedQuery checks that a value with no
// mapping is reported rather than written: Stations takes normalised queries
// only, so this is a caller's bug, not a contract error.
func TestStationSearchRejectsUnnormalisedQuery(t *testing.T) {
	c := seededClient(t)
	ctx := context.Background()
	for name, q := range map[string]search.StationQuery{
		"Location": {ReferenceSystem: "Sol", Sort: search.SortDistance, Location: "underwater"},
		"Sort":     {ReferenceSystem: "Sol", Location: search.LocationAny, Sort: search.SortPrice}, // no market part, so Normalize refuses it
		"Service":  {ReferenceSystem: "Sol", Location: search.LocationAny, Sort: search.SortDistance, Services: []search.StationService{"spa"}},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := c.stationSearch(ctx, q)
			if err == nil {
				t.Fatal("no error")
			}
			if _, ok := err.(*search.SourceContractError); ok {
				t.Errorf("error = %v; an unmapped value is the caller's bug, not Spansh's", err)
			}
		})
	}
}
