package search_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// strictQuery asks for something of every kind VerifyStations checks.
func strictQuery(t *testing.T) search.StationQuery {
	t.Helper()
	q, err := search.StationQuery{
		ReferenceSystem: "Sol",
		MaxDistanceLY:   200,
		Services:        []search.StationService{search.ServiceInterstellarFactors, search.ServiceRefuel},
		MaterialTraders: []search.MaterialTrader{search.TraderRaw, search.TraderEncoded},
		TechBrokers:     []search.TechBroker{search.BrokerGuardian},
		LargePadOnly:    true,
		MaxArrivalLS:    5000,
		Location:        search.LocationOrbital,
		Limit:           3,
	}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	return q
}

// strictRow satisfies strictQuery at the given distance.
func strictRow(id uint64, distance float64) search.Station {
	return search.Station{
		MarketID:   id,
		Name:       "Station " + string(rune('A'+id%26)),
		Type:       "Coriolis Starport",
		Class:      search.ClassStation,
		SystemName: "Somewhere",
		DistanceLY: distance,
		ArrivalLS:  1200,
		Planetary:  false,
		LargestPad: search.PadLarge,
		Services: []search.StationService{
			search.ServiceMarket, search.ServiceRefuel, search.ServiceInterstellarFactors,
		},
		MaterialTrader: search.TraderRaw,
		TechBroker:     search.BrokerGuardian,
		UpdatedAt:      time.Date(2026, 12, 4, 15, 8, 17, 0, time.UTC),
	}
}

func strictPage() search.StationPage {
	return search.StationPage{
		Stations: []search.Station{strictRow(1, 12.5), strictRow(2, 12.5), strictRow(3, 150)},
		Total:    42,
		Page:     0,
		Limit:    3,
	}
}

func TestVerifyStationsAccepts(t *testing.T) {
	t.Run("rows that satisfy every filter", func(t *testing.T) {
		if err := search.VerifyStations(strictQuery(t), strictPage()); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("empty page", func(t *testing.T) {
		if err := search.VerifyStations(strictQuery(t), search.StationPage{}); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("limits met exactly or within rounding", func(t *testing.T) {
		p := strictPage()
		p.Stations[1].DistanceLY = 200
		p.Stations[1].ArrivalLS = 5000.0001
		p.Stations[2].DistanceLY = 200.0001
		p.Stations[2].ArrivalLS = 5000
		if err := search.VerifyStations(strictQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("order within rounding", func(t *testing.T) {
		p := strictPage()
		p.Stations[0].DistanceLY = 12.5000001
		if err := search.VerifyStations(strictQuery(t), p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("loose query accepts any class, pad and location", func(t *testing.T) {
		q, err := search.StationQuery{
			ReferenceSystem: "Sol", IncludeFleetCarriers: true, IncludeSettlements: true,
		}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		carrier := search.Station{Class: search.ClassFleetCarrier, DistanceLY: 1, LargestPad: search.PadLarge}
		settlement := search.Station{Class: search.ClassSettlement, DistanceLY: 2, Planetary: true, LargestPad: search.PadSmall}
		unknown := search.Station{Class: search.ClassStation, DistanceLY: 3e6, ArrivalLS: 9e9, LargestPad: search.PadUnknown}
		p := search.StationPage{Stations: []search.Station{carrier, settlement, unknown}}
		if err := search.VerifyStations(q, p); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("planetary when planetary asked", func(t *testing.T) {
		q := strictQuery(t)
		q.Location = search.LocationPlanetary
		p := strictPage()
		for i := range p.Stations {
			p.Stations[i].Planetary = true
		}
		if err := search.VerifyStations(q, p); err != nil {
			t.Fatal(err)
		}
	})
}

func TestVerifyStationsRejects(t *testing.T) {
	tests := []struct {
		name   string
		mod    func(q *search.StationQuery, p *search.StationPage)
		detail string // part of the error's Detail
	}{
		{"beyond distance", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[2].DistanceLY = 201
		}, "beyond the limit of 200 ly"},
		{"missing required service", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[1].Services = []search.StationService{search.ServiceRefuel, search.ServiceMarket}
		}, "interstellar_factors"},
		{"excluded fleet carrier", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[0].Class = search.ClassFleetCarrier
		}, "fleet carrier"},
		{"excluded settlement", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[0].Class = search.ClassSettlement
		}, "settlement"},
		{"wrong material trader", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[1].MaterialTrader = search.TraderManufactured
		}, "material trader"},
		{"no material trader", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[1].MaterialTrader = ""
		}, "material trader"},
		{"wrong tech broker", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[2].TechBroker = search.BrokerHuman
		}, "technology broker"},
		{"no large pad", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[0].LargestPad = search.PadMedium
		}, "large pad"},
		{"unknown pad when large required", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[0].LargestPad = search.PadUnknown
		}, "large pad"},
		{"beyond arrival", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[1].ArrivalLS = 5001
		}, "beyond the limit of 5000 ls"},
		{"planetary when orbital asked", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[2].Planetary = true
		}, "orbital was asked"},
		{"orbital when planetary asked", func(q *search.StationQuery, p *search.StationPage) {
			q.Location = search.LocationPlanetary
			p.Stations[0].Planetary = true
			p.Stations[1].Planetary = true
		}, "planetary was asked"},
		{"out of order", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations[0].DistanceLY = 13
		}, "not in order of distance"},
		{"more rows than the limit", func(_ *search.StationQuery, p *search.StationPage) {
			p.Stations = append(p.Stations, strictRow(4, 160))
		}, "4 rows on a page of at most 3"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			q, p := strictQuery(t), strictPage()
			tc.mod(&q, &p)
			err := search.VerifyStations(q, p)
			var ce *search.SourceContractError
			if !errors.As(err, &ce) {
				t.Fatalf("VerifyStations = %v, want *SourceContractError", err)
			}
			if !strings.Contains(ce.Detail, tc.detail) {
				t.Errorf("Detail = %q, want it to contain %q", ce.Detail, tc.detail)
			}
		})
	}
}

func TestVerifyStationsNeedsANormalisedSort(t *testing.T) {
	q := strictQuery(t)
	q.Sort = ""
	err := search.VerifyStations(q, strictPage())
	var ce *search.SourceContractError
	if err == nil || errors.As(err, &ce) {
		t.Fatalf("VerifyStations with no sort = %v, want an error that does not blame the source", err)
	}
}

// TestIncludesClass checks the rule for which classes a query admits, for
// each class under each setting of the two include flags. A class added to
// the closed set without a row here fails the test.
func TestIncludesClass(t *testing.T) {
	// want holds, per class, whether it is included with the flags
	// {neither, carriers only, settlements only, both}.
	want := map[search.StationClass][4]bool{
		search.ClassStation:      {true, true, true, true},
		search.ClassFleetCarrier: {false, true, false, true},
		search.ClassSettlement:   {false, false, true, true},
	}
	flags := [4]struct{ carriers, settlements bool }{{false, false}, {true, false}, {false, true}, {true, true}}
	for _, class := range search.AllStationClasses() {
		w, ok := want[class]
		if !ok {
			t.Errorf("no expectation for the class %q", class)
			continue
		}
		for i, f := range flags {
			q := search.StationQuery{IncludeFleetCarriers: f.carriers, IncludeSettlements: f.settlements}
			if got := q.IncludesClass(class); got != w[i] {
				t.Errorf("IncludesClass(%q) with carriers %t, settlements %t = %t, want %t",
					class, f.carriers, f.settlements, got, w[i])
			}
		}
	}
}
