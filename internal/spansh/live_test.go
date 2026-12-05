package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// The live tests call the real Spansh API, read-only. They run only with the
// test flag -live:
//
//	go test ./internal/spansh -run '^TestLive' -v -args -live
//
// Every live test shares one client, so its calls stay at least
// upstream.DefaultMinInterval apart across the whole suite, and the lists
// and lookups it caches are fetched once. The suite makes about 56 calls,
// and every search asks for a page of 3. Later cycles add their live tests
// here and use liveClient, liveUserAgent and liveBaseURL rather than their
// own.
//
// If Spansh answers differently from the verified research, a live test
// fails. Do not change a filter shape, a verification rule or a golden file
// to make it pass: report what was sent and what came back.
var live = flag.Bool("live", false, "run the live tests against the real Spansh API")

const (
	// liveUserAgent is the program's User-Agent: buildinfo.Name + "/" +
	// buildinfo.Version. The archtest rules forbid this package's tests to
	// import buildinfo, so the value is written out here, once, for every
	// live test of this package.
	liveUserAgent = "elite-mcp/dev"
	// liveBaseURL is Spansh's API, as config.DefaultSpanshURL gives it. The
	// archtest rules forbid this package's tests to import config.
	liveBaseURL = "https://spansh.co.uk"
	// liveTimeout bounds each live test.
	liveTimeout = 3 * time.Minute
)

var (
	liveOnce   sync.Once
	liveSpansh *Client
)

// liveClient skips the test unless -live is given, and otherwise returns the
// suite's shared adapter, a search service over it, and a context for the
// test.
func liveClient(t *testing.T) (*Client, *search.Service, context.Context) {
	t.Helper()
	if !*live {
		t.Skip("calls the real Spansh API; run with -args -live")
	}
	liveOnce.Do(func() {
		liveSpansh = New(upstream.New(upstream.Options{UserAgent: liveUserAgent}), liveBaseURL)
	})
	ctx, cancel := context.WithTimeout(context.Background(), liveTimeout)
	t.Cleanup(cancel)
	return liveSpansh, search.NewService(liveSpansh, nil), ctx
}

// TestLiveSystemLookup checks that five well-known systems resolve on an
// exact name and that a misspelt name does not.
func TestLiveSystemLookup(t *testing.T) {
	c, svc, ctx := liveClient(t)
	for _, name := range []string{"Sol", "Shinrarta Dezhra", "Deciat", "Lave", "Achenar"} {
		found, err := c.FindSystems(ctx, name)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if !slices.ContainsFunc(found, func(s search.System) bool { return strings.EqualFold(s.Name, name) }) {
			t.Errorf("%s: no exact match among %q", name, names(found))
		}
	}

	// Spansh's lookup answers a misspelt name with its near match. The
	// search must refuse it and offer the near match.
	const misspelt = "Shinrata Dezra"
	_, err := svc.Stations(ctx, search.StationQuery{ReferenceSystem: misspelt, Limit: 3})
	var unknown *search.UnknownSystemError
	if !errors.As(err, &unknown) {
		t.Fatalf("%s: error = %v, want an *search.UnknownSystemError", misspelt, err)
	}
	if !slices.Contains(unknown.Candidates, "Shinrarta Dezhra") {
		t.Errorf("%s: candidates %q lack the near match", misspelt, unknown.Candidates)
	}
}

// TestLiveValueLists checks that every mapped string, and both excluded type
// strings, are in Spansh's lists today.
func TestLiveValueLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	check := func(field listField, want []string) {
		t.Helper()
		list, err := c.list(ctx, field)
		if err != nil {
			t.Fatalf("%s: %v", field.name, err)
		}
		for _, s := range want {
			if !slices.Contains(list, s) {
				t.Errorf("%s: %q is not in Spansh's list %q", field.name, s, list)
			}
		}
	}
	check(fieldServices, mapValues(serviceNames))
	check(fieldMaterialTrader, mapValues(traderNames))
	check(fieldTechnologyBroker, mapValues(brokerNames))
	check(fieldType, mapValues(classTypes))
}

func mapValues[K comparable](m map[K]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// TestLiveStationSearches runs each search of the golden set against the
// real Spansh through search.Service: it must pass verification and return
// at least one row.
func TestLiveStationSearches(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, c := range stationCases {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Stations(ctx, c.query)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Fatal("no rows")
			}
			t.Logf("%d of %d (capped %t); first %q in %s at %g ly",
				len(page.Stations), page.Total, page.TotalIsCapped,
				page.Stations[0].Name, page.Stations[0].SystemName, page.Stations[0].DistanceLY)
		})
	}
}

// TestLiveCommodityNames checks that Spansh's commodity list holds the
// commodities of the market scenarios, spelt as the research found them,
// and is about as long as it was.
func TestLiveCommodityNames(t *testing.T) {
	c, _, ctx := liveClient(t)
	names, err := c.Names(ctx, search.VocabCommodity)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Tritium", "Platinum", "Agronomic Treatment"} {
		if !slices.Contains(names, want) {
			t.Errorf("%q is not in Spansh's commodity list", want)
		}
	}
	if len(names) < 300 {
		t.Errorf("%d commodity names, want at least 300", len(names))
	}
	t.Logf("%d commodity names", len(names))
}

// TestLiveMarketSearches runs a market search on each side against the real
// Spansh through search.Service, with a 7-day age limit: each must pass
// verification, the freshness window included, and return at least one
// row.
func TestLiveMarketSearches(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, c := range []struct {
		name string
		q    search.StationQuery
	}{
		// The default minimum quantity: at least 1 in stock.
		{"BuyTritiumWithin100", search.StationQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 100, MaxAgeDays: 7, Limit: 3,
			Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy},
		}},
		{"SellGoldWithin40", search.StationQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 40, MaxAgeDays: 7, Limit: 3,
			Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinQuantity: 1000},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Stations(ctx, c.q)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Fatal("no rows")
			}
			first := page.Stations[0]
			t.Logf("%d of %d (capped %t); first %q in %s at %g ly: %+v, market data from %s",
				len(page.Stations), page.Total, page.TotalIsCapped, first.Name, first.SystemName,
				first.DistanceLY, *first.Market, first.MarketUpdatedAt.Format(time.RFC3339))
			for i, s := range page.Stations {
				if price, _ := s.Market.For(c.q.Market.Side); price == 0 {
					// Not a rule (plan: prices of zero); reported for the owner.
					t.Logf("row %d (%s) has a price of 0 on the asked side", i, s.Name)
				}
			}
		})
	}
}

// TestLiveShipAndModuleLists checks that Spansh's ship and module lists
// hold the names the scenarios and the research rely on, spelt as the
// research found them, and that the module lists hold every class the
// domain allows and the ratings the searches use.
func TestLiveShipAndModuleLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	check := func(field listField, want []string) {
		t.Helper()
		list, err := c.list(ctx, field)
		if err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		for _, s := range want {
			if !slices.Contains(list, s) {
				t.Errorf("%s: %q is not in Spansh's list %q", field, s, list)
			}
		}
		t.Logf("%s: %d values", field, len(list))
	}
	check(fieldShips, []string{"Python MkII", "Python", "Anaconda"})
	check(fieldModules, []string{"Frame Shift Drive", "Fuel Scoop", "Life Support"})
	var classes []string
	for class := search.MinModuleClass; class <= search.MaxModuleClass; class++ {
		classes = append(classes, strconv.Itoa(class))
	}
	check(fieldModuleClass, classes)
	check(fieldModuleRating, []string{ratingNames[search.RatingA], ratingNames[search.RatingD]})
}

// TestLiveShipAndModuleSearches runs each ship and module search of the
// golden set against the real Spansh through search.Service, with the
// default 30-day age limit: each must pass verification, the class and
// rating of every module on one offer and the freshness window included,
// and return at least one row.
func TestLiveShipAndModuleSearches(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, c := range shipModuleCases {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Stations(ctx, c.query)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Fatal("no rows")
			}
			first := page.Stations[0]
			t.Logf("%d of %d (capped %t); first %q in %s at %g ly: ships %s, modules %s (%d more), shipyard data from %s, outfitting data from %s",
				len(page.Stations), page.Total, page.TotalIsCapped, first.Name, first.SystemName, first.DistanceLY,
				offersText(first.Ships), offersText(first.Modules), first.ModulesOmitted,
				first.ShipyardUpdatedAt.Format(time.RFC3339), first.OutfittingUpdatedAt.Format(time.RFC3339))
		})
	}
}

// TestLiveBodyLists checks that Spansh's body value lists hold the names
// the scenarios and the research rely on, spelt as the research found them,
// and every string the body signal and ring type mappings give.
func TestLiveBodyLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	check := func(field listField, want []string) {
		t.Helper()
		list, err := c.list(ctx, field)
		if err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		for _, s := range want {
			if !slices.Contains(list, s) {
				t.Errorf("%s: %q is not in Spansh's list %q", field, s, list)
			}
		}
		t.Logf("%s: %d values", field, len(list))
	}
	check(fieldMaterials, []string{"Polonium", "Tungsten"})
	check(fieldRingSignals, []string{"Painite", "Low Temperature Diamonds"})
	check(fieldSubtype, []string{"Earth-like world"})
	check(fieldRings, mapValues(ringTypeNames))
	check(fieldSignals, mapValues(signalNames))
}

// TestLiveBodySearches runs each body search of the golden set against the
// real Spansh through search.Service: it must pass verification and return
// at least one row.
func TestLiveBodySearches(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, c := range bodyCases {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Bodies(ctx, c.query)
			if err != nil {
				t.Fatalf("Bodies: %v", err)
			}
			if len(page.Bodies) == 0 {
				t.Fatal("no rows")
			}
			first := page.Bodies[0]
			t.Logf("%d of %d (capped %t); first %q (%s, %s) in %s at %g ly: materials %+v, signals %+v, rings %+v (%d more)",
				len(page.Bodies), page.Total, page.TotalIsCapped, first.Name, first.Type, first.Subtype,
				first.SystemName, first.DistanceLY, first.Materials, first.Signals, first.Rings, first.RingsOmitted)
		})
	}
}

// TestLiveSystemLists checks that Spansh's system value lists hold the names
// the scenarios and the research rely on, spelt as the research found them,
// and every string the allegiance, security and Power state mappings give.
// Junk values in the security list are logged, not required.
func TestLiveSystemLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	check := func(field listField, want []string) []string {
		t.Helper()
		list, err := c.list(ctx, field)
		if err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		for _, s := range want {
			if !slices.Contains(list, s) {
				t.Errorf("%s: %q is not in Spansh's list %q", field, s, list)
			}
		}
		t.Logf("%s: %d values", field, len(list))
		return list
	}
	check(fieldControllingPower, []string{"Jerome Archer"})
	check(fieldFactionStates, []string{"Boom", "Civil War"})
	check(fieldAllegiance, mapValues(allegianceNames))
	check(fieldPowerState, mapValues(powerStateNames))
	for _, v := range check(fieldSecurity, mapValues(securityNames)) {
		if _, ok := securitiesByName[v]; !ok {
			t.Logf("security: %q is not mapped and is never sent", v)
		}
	}
}

// TestLiveSystemSearches runs each system search of the golden set against
// the real Spansh through search.Service: it must pass verification and
// return at least one row.
func TestLiveSystemSearches(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, c := range systemCases {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Systems(ctx, c.query)
			if err != nil {
				t.Fatalf("Systems: %v", err)
			}
			if len(page.Systems) == 0 {
				t.Fatal("no rows")
			}
			first := page.Systems[0]
			t.Logf("%d of %d (capped %t); first %q at %g ly: %s, %s, population %d, controlled by %q (%s), factions %+v (%d more)",
				len(page.Systems), page.Total, page.TotalIsCapped, first.Name, first.DistanceLY, first.Allegiance,
				first.Security, first.Population, first.ControllingPower, first.PowerState, first.Factions, first.FactionsOmitted)
		})
	}
}

// TestLiveMalformedRequestIsCaught sends, raw, the Interstellar Factors
// search with its services filter in the wrong shape. Spansh must either
// refuse it or answer with rows that verification rejects.
func TestLiveMalformedRequestIsCaught(t *testing.T) {
	c, _, ctx := liveClient(t)
	body := json.RawMessage(readFile(t, "requests/raw/services_wrong_shape.json"))

	var raw json.RawMessage
	err := c.http.PostJSON(ctx, c.base+stationSearchPath, body, &raw)
	var status *upstream.StatusError
	switch {
	case errors.As(err, &status) && status.Code >= 400 && status.Code < 500:
		t.Logf("refused with HTTP status %d", status.Code)
		return
	case err != nil:
		t.Fatalf("PostJSON: %v", err)
	}

	page, err := decodeStations(raw, selection{})
	if err != nil {
		t.Fatalf("decoding: %v", err)
	}
	q, err := interstellarFactorsQuery().Normalize()
	if err != nil {
		t.Fatal(err)
	}
	page.Page, page.Limit = q.Page, q.Limit
	err = search.VerifyStations(q, page)
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("verification = %v, want a contract error; %d rows came back", err, len(page.Stations))
	}
	t.Logf("caught: %s", ce.Detail)
}
