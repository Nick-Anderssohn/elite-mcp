package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"math"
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
// and lookups it caches are fetched once. The suite makes about 230 calls.
// Every search asks for a page of 3, apart from these: the star search for
// any star and TestLiveFactions' search for a faction that must be absent
// ask for 10; the two system searches of TestLiveDistanceMatchesSpansh ask
// for 4; the search of TestLiveCarrierDockingAccess and the first of
// TestLiveSortedSystems, by a number, ask for 25, and so do the seven of
// TestLiveSortedBodies, six for bodies and one for stars; and the search for
// every faction of Sol, the search that looks for a faction's name as typed
// when the name lookup does not offer it, and the two station market searches
// of TestLiveStationMarket ask for 1. Later cycles add their live tests here
// and use liveClient, liveUserAgent and liveBaseURL rather than their own.
//
// If Spansh answers differently from the verified research, a live test
// fails. Do not change a filter shape, a verification rule or a golden file
// to make it pass: report what was sent and what came back.
var live = flag.Bool("live", false, "run the live tests against the real Spansh API")

const (
	// liveUserAgent is the program's User-Agent as buildinfo.UserAgent gives
	// it for a build with no version set. The archtest rules forbid this
	// package's tests to import buildinfo, so the value is written out here,
	// once, for every live test of this package.
	liveUserAgent = "elite-mcp/dev (+https://github.com/Nick-Anderssohn/elite-mcp)"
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

// skipUnlessLive skips the test unless -live is given. A test whose subtests
// each call liveClient calls it first, so that it shows as skipped itself.
func skipUnlessLive(t *testing.T) {
	t.Helper()
	if !*live {
		t.Skip("calls the real Spansh API; run with -args -live")
	}
}

// liveClient skips the test unless -live is given, and otherwise returns the
// suite's shared adapter, a search service over it, and a context for the
// test.
func liveClient(t *testing.T) (*Client, *search.Service, context.Context) {
	t.Helper()
	skipUnlessLive(t)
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

// TestLiveUnknownPlot asks after a plot id Spansh never gave, made up in the
// shape of its own, and wants "no such plot". Asking starts no plot, and no
// test of this package may start one: a plot keeps Spansh busy for most of a
// minute.
func TestLiveUnknownPlot(t *testing.T) {
	c, _, ctx := liveClient(t)
	p, err := c.RoutePlot(ctx, "00000000-0000-11F2-82EF-000000000000")
	if err != nil {
		t.Fatalf("RoutePlot: %v", err)
	}
	if p.State != search.PlotNotKnown {
		t.Errorf("state %q, want %q", p.State, search.PlotNotKnown)
	}
}

// TestLiveValueLists checks that every mapped string, and both excluded type
// strings, are in Spansh's lists today: among them every government and
// station type the mappings give, criminal's Anarchy included, and that the
// prohibited goods list holds Narcotics, which the recorded search asks for.
// A word of the stations' allegiance list the server does not map is logged:
// no answer warns of one, and Frontline Solutions has long been the only one.
func TestLiveValueLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	check := func(field listField, want []string) []string {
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
		return list
	}
	check(fieldServices, mapValues(serviceNames))
	check(fieldMaterialTrader, mapValues(traderNames))
	check(fieldTechnologyBroker, mapValues(brokerNames))
	check(fieldType, mapValues(classTypes))
	check(fieldGovernment, mapValues(governmentNames))
	check(fieldType, mapValues(stationTypeNames))
	check(fieldProhibitedCommodities, []string{"Narcotics"})
	for _, v := range check(fieldStationAllegiance, mapValues(stationAllegianceNames)) {
		if _, ok := allegiancesByName[v]; !ok {
			t.Logf("allegiance: %q is not mapped", v)
		}
	}
}

// TestLiveStationFilters runs searches by the station filters that no case
// of stationCases holds against the real Spansh, on the real clock, through
// search.Service: each must pass verification, which checks every filter on
// every row, and return rows. CriminalSurfaceSince is the recorded search of
// criminal_surface_since: the government criminal, sent as Anarchy, the types
// planetary_outpost and planetary_port, and a record updated since
// 2026-12-09T00:00:00Z. It logs how many rows give a body.
func TestLiveStationFilters(t *testing.T) {
	skipUnlessLive(t)
	t.Run("CriminalSurfaceSince", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Stations(ctx, criminalSurfaceSinceQuery())
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if len(page.Stations) == 0 {
			t.Fatal("no rows")
		}
		withBody := 0
		for _, s := range page.Stations {
			if s.Body != "" {
				withBody++
			}
		}
		t.Logf("%d of %d (capped %t); %d rows give a body; %d notes", len(page.Stations), page.Total, page.TotalIsCapped,
			withBody, len(page.Unmapped))
	})
}

// TestLiveCoveredLists fetches each list the warning covers and logs one line
// for each: how many values it holds and how many the mapping lacks, followed
// by those values, read by the function the notes are made with
// (coveredList.unmapped). A value the mapping lacks is not a failure: a
// search by its filter warns of it. The test fails only when a list cannot be
// fetched or decoded. TestLiveSystemLists keeps its failure on a security
// value the mapping lacks.
func TestLiveCoveredLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	for _, l := range coveredLists {
		list, err := c.list(ctx, l.field)
		if err != nil {
			t.Errorf("%s: %v", l.field, err)
			continue
		}
		unmapped := l.unmapped(list)
		// Two lists are named government: the path says whose each is.
		line := fmt.Sprintf("covered list %s (%s): %d values, %d not mapped", l.field, l.field.path(), len(list), len(unmapped))
		if len(unmapped) > 0 {
			line += fmt.Sprintf(": %q", unmapped)
		}
		t.Log(line)
	}
}

func mapValues[K comparable](m map[K]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v)
	}
	slices.Sort(out)
	return out
}

// mapManyValues is mapValues for a map whose values are lists: every string
// of every list, sorted.
func mapManyValues[K comparable](m map[K][]string) []string {
	var out []string
	for _, v := range m {
		out = append(out, v...)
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
// hold the names the scenarios, the research and the tool descriptions rely
// on, spelt as the research found them, and that the module lists hold every class the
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
	// find_ships_and_modules' description names each model of frame shift
	// drive by Spansh's name for it.
	check(fieldModules, []string{"Frame Shift Drive", "Frame Shift Drive (SCO)",
		"Mk II Supercharge Optimised Frame Shift Drive (SCO)", "Fuel Scoop", "Life Support"})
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
// every string the body signal, ring type and Power state mappings give,
// and, in the list of the Powers that control a body's system, every name of
// the Power vocabulary's list, the systems search's controlling_power. The
// genuses list must hold exactly the names genusNames gives: a name it holds
// that the mapping lacks fails the test, so a genus Spansh adds, Radicoida
// under any name among them, is seen here before the genera text's sentence
// on Radicoida turns false. The type list must hold every body type's name,
// and one it holds that the mapping lacks is logged; the two class lists must
// hold the classes the recorded search asks for. The list of the gases of an
// atmosphere must hold Carbon dioxide, which a recorded search is sorted by, and
// that of the parts of a solid body exactly Ice, Metal and Rock, the names a
// model is given for that order.
func TestLiveBodyLists(t *testing.T) {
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
	check(fieldMaterials, []string{"Polonium", "Tungsten"})
	check(fieldRingSignals, []string{"Painite", "Low Temperature Diamonds"})
	check(fieldSubtype, []string{"Earth-like world"})
	check(fieldRings, mapValues(ringTypeNames))
	check(fieldSignals, mapValues(signalNames))
	check(fieldSystemPowerState, mapValues(powerStateNames))
	for _, v := range check(fieldBodyType, mapValues(bodyTypeNames)) {
		if _, ok := bodyTypesByName[v]; !ok {
			t.Logf("type: %q is not mapped", v)
		}
	}
	check(fieldSpectralClass, []string{"M4", "M5"})
	check(fieldLuminosityClass, []string{"V", "Va"})
	check(fieldAtmosphereComposition, []string{"Carbon dioxide"})
	solids := []string{"Ice", "Metal", "Rock"}
	for _, v := range check(fieldSolidComposition, solids) {
		if !slices.Contains(solids, v) {
			t.Errorf("solid_composition: %q is new, and the text of sort_name gives three names", v)
		}
	}
	powers, err := c.Names(ctx, search.VocabPower)
	if err != nil {
		t.Fatalf("%s: %v", search.VocabPower, err)
	}
	check(fieldSystemControllingPower, powers)
	for _, v := range check(fieldGenuses, mapValues(genusNames)) {
		if _, ok := generaByName[v]; !ok {
			t.Errorf("genuses: %q is not mapped, so no search can ask for it", v)
		}
	}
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
			t.Logf("%d of %d (capped %t); first %q (%s, %s) in %s at %g ly: materials %+v, signals %+v, genera %q, rings %+v (%d more)",
				len(page.Bodies), page.Total, page.TotalIsCapped, first.Name, first.Type, first.Subtype,
				first.SystemName, first.DistanceLY, first.Materials, first.Signals, first.Genera, first.Rings, first.RingsOmitted)
		})
	}
}

// TestLiveSystemLists checks that Spansh's system value lists hold the names
// the scenarios and the research rely on, spelt as the research found them,
// every string the allegiance, Power state, government and primary economy
// mappings give, and those of a faction's government and allegiance, whose
// other values it logs, and each security level's current name, logging an older
// spelling of a level that the security list no longer holds, and, in the
// stations list, every service the service mapping gives and the types of
// fleet carriers and settlements. A value of the security list that
// the security mapping lacks fails it, since such a value is never sent and a
// row holding it decodes with no security: it is how the next rename of a
// level by Spansh is caught.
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
	controlling := check(fieldControllingPower, []string{"Jerome Archer"})
	// A row can show every Power of the power list only while the list fits
	// the bounds: a Power the game adds is seen here before a row loses it.
	if problems := powerListProblems(check(fieldPower, []string{"Jerome Archer"}), controlling); len(problems) > 0 {
		t.Errorf("power: %q", problems)
	}
	check(fieldFactionStates, []string{"Boom", "Civil War"})
	// Neither list of a faction's values warns in an answer of a value the
	// mapping lacks, so one is seen here.
	for _, unmapped := range []struct {
		field  listField
		mapped []string
	}{{fieldFactionGovernment, mapValues(factionGovernmentNames)}, {fieldFactionAllegiance, mapValues(factionAllegianceNames)}} {
		for _, v := range check(unmapped.field, unmapped.mapped) {
			if !slices.Contains(unmapped.mapped, v) {
				t.Logf("%s: %q is not mapped", unmapped.field, v)
			}
		}
	}
	// A search for a station's service sends a mapped service from the
	// stations list's services, and every type of its types but the two the
	// classes name, both of which must be there.
	check(fieldStationServices, mapValues(serviceNames))
	check(fieldStationTypes, mapValues(classTypes))
	check(fieldAllegiance, mapValues(allegianceNames))
	check(fieldPowerState, mapValues(powerStateNames))
	check(fieldSystemGovernment, mapValues(systemGovernmentNames))
	check(fieldPrimaryEconomy, mapValues(economyNames))
	// Each level's current name must be in the security list. An older
	// spelling is sent only while the list holds it, so one the list no
	// longer holds is logged, not failed: Spansh's list has been seen to drop
	// a value once no record held it, and the mapping can then lose it.
	security := check(fieldSecurity, currentSpellings(securityNames))
	for _, v := range olderSpellings(securityNames) {
		if !slices.Contains(security, v) {
			t.Logf("security: the older spelling %q is no longer listed and is not sent", v)
		}
	}
	for _, v := range security {
		if _, ok := securitiesByName[v]; !ok {
			t.Errorf("security: %q is not mapped and is never sent", v)
		}
	}
}

// currentSpellings is the first string of each list of m, the current name
// of a value mappedSpellings sends, sorted.
func currentSpellings[K comparable](m map[K][]string) []string {
	var out []string
	for _, v := range m {
		if len(v) > 0 {
			out = append(out, v[0])
		}
	}
	slices.Sort(out)
	return out
}

// olderSpellings is every string of each list of m after its first, the
// older spellings mappedSpellings sends while Spansh lists them, sorted.
func olderSpellings[K comparable](m map[K][]string) []string {
	var out []string
	for _, v := range m {
		if len(v) > 1 {
			out = append(out, v[1:]...)
		}
	}
	slices.Sort(out)
	return out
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
			t.Logf("%d of %d (capped %t); first %q at %g ly: %s, %s, %s, %s, population %d, controlled by %q (%s), factions %+v (%d more)",
				len(page.Systems), page.Total, page.TotalIsCapped, first.Name, first.DistanceLY, first.Allegiance,
				first.Security, first.Government, first.PrimaryEconomy, first.Population, first.ControllingPower, first.PowerState, first.Factions, first.FactionsOmitted)
		})
	}
}

// TestLiveBodyFiltersThatLeaveStarsOut checks the filters the find_bodies
// description names as leaving stars out: a body search for red dwarfs
// within 30 ly of Sol finds some alone, and none with any one of them. A star
// record has no is_landable, gravity, materials or signals key. It also
// checks what the description says of volcanism and atmosphere: a volcanism
// filter holding every value of the live list finds no star, nor does an
// atmosphere filter holding every value but No atmosphere, and No atmosphere
// alone finds them, because it is every star's atmosphere.
func TestLiveBodyFiltersThatLeaveStarsOut(t *testing.T) {
	c, svc, ctx := liveClient(t)
	volcanism, err := c.list(ctx, fieldVolcanism)
	if err != nil {
		t.Fatal(err)
	}
	atmospheres, err := c.list(ctx, fieldAtmosphere)
	if err != nil {
		t.Fatal(err)
	}
	notNone := slices.DeleteFunc(slices.Clone(atmospheres), func(a string) bool { return a == noAtmosphere })
	if len(notNone) != len(atmospheres)-1 {
		t.Fatalf("the atmosphere list %q does not hold %q once", atmospheres, noAtmosphere)
	}
	base := search.BodyQuery{ReferenceSystem: "Sol", MaxDistanceLY: 30, Limit: 3, Subtypes: []string{"M (Red dwarf) Star"}}
	with := func(change func(*search.BodyQuery)) search.BodyQuery {
		q := base
		change(&q)
		return q
	}
	for _, c := range []struct {
		name     string
		query    search.BodyQuery
		wantRows bool
	}{
		{"alone", base, true},
		{"landable_true", with(func(q *search.BodyQuery) { q.Landable = landable(true) }), false},
		{"landable_false", with(func(q *search.BodyQuery) { q.Landable = landable(false) }), false},
		{"gravity", with(func(q *search.BodyQuery) { q.MaxGravityG = 500 }), false},
		{"material", with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "Iron"}}
		}), false},
		{"signal", with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{Kind: search.SignalBiological}}
		}), false},
		{"volcanism", with(func(q *search.BodyQuery) { q.Volcanism = volcanism }), false},
		{"atmosphere", with(func(q *search.BodyQuery) { q.Atmospheres = notNone }), false},
		{"no_atmosphere_keeps_stars", with(func(q *search.BodyQuery) { q.Atmospheres = []string{noAtmosphere} }), true},
	} {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Bodies(ctx, c.query)
			if err != nil {
				t.Fatalf("Bodies: %v", err)
			}
			switch {
			case c.wantRows && len(page.Bodies) == 0:
				t.Fatal("no rows")
			case !c.wantRows && len(page.Bodies) > 0:
				t.Fatalf("%d of %d rows, first %q (%s); want none", len(page.Bodies), page.Total, page.Bodies[0].Name, page.Bodies[0].Type)
			}
			t.Logf("%d of %d (capped %t)", len(page.Bodies), page.Total, page.TotalIsCapped)
		})
	}
}

// TestLiveStarLists checks that Spansh's bodies type list holds Star, which
// every star search sends, and that its subtype list holds every subtype the
// star kind mapping gives.
func TestLiveStarLists(t *testing.T) {
	c, _, ctx := liveClient(t)
	types, err := c.list(ctx, fieldBodyType)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(types, starType) {
		t.Errorf("type: %q is not in Spansh's list %q", starType, types)
	}
	subtypes, err := c.list(ctx, fieldSubtype)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range search.AllStarKinds() {
		for _, s := range starSubtypes[k] {
			if !slices.Contains(subtypes, s) {
				t.Errorf("subtype: %v maps to %q, which is not in Spansh's list", k, s)
			}
		}
	}
	t.Logf("type: %q; subtype: %d values", types, len(subtypes))
}

// TestLiveEveryStarSubtypeIsMapped checks that Spansh's subtype list holds no
// star subtype the kind mapping lacks. A star subtype Spansh adds later would
// decode with no kind and never be searched for by kind, so it must be
// noticed here. A star subtype is one whose name ends in Star or names a
// black hole.
func TestLiveEveryStarSubtypeIsMapped(t *testing.T) {
	c, _, ctx := liveClient(t)
	subtypes, err := c.list(ctx, fieldSubtype)
	if err != nil {
		t.Fatal(err)
	}
	stars := 0
	for _, s := range subtypes {
		if !isStarSubtype(s) {
			continue
		}
		stars++
		if _, ok := starKindsBySubtype[s]; !ok {
			t.Errorf("Spansh's star subtype %q has no kind", s)
		}
	}
	t.Logf("%d star subtypes of %d", stars, len(subtypes))
}

// TestLiveStarSearches runs each star search of the golden set against the
// real Spansh through search.Service: it must pass verification and return
// at least one row.
func TestLiveStarSearches(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, c := range starCases {
		t.Run(c.name, func(t *testing.T) {
			page, err := svc.Stars(ctx, c.query)
			if err != nil {
				t.Fatalf("Stars: %v", err)
			}
			if len(page.Stars) == 0 {
				t.Fatal("no rows")
			}
			first := page.Stars[0]
			t.Logf("%d of %d (capped %t); first %q (%s, %s, %s %s, main %t) in %s at %g ly, %g ls",
				len(page.Stars), page.Total, page.TotalIsCapped, first.Name, first.Kind, first.Subtype,
				first.SpectralClass, first.LuminosityClass, first.MainStar, first.SystemName, first.DistanceLY, first.ArrivalLS)
		})
	}
}

// TestLiveEveryKindFindsStars searches for each star kind alone, from Sol
// with no distance limit: each must pass verification and return at least
// one row, every row of that kind.
func TestLiveEveryKindFindsStars(t *testing.T) {
	_, svc, ctx := liveClient(t)
	for _, k := range search.AllStarKinds() {
		t.Run(string(k), func(t *testing.T) {
			page, err := svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", Kinds: []search.StarKind{k}, Limit: 3})
			if err != nil {
				t.Fatalf("Stars: %v", err)
			}
			if len(page.Stars) == 0 {
				t.Fatal("no rows")
			}
			for _, s := range page.Stars {
				if s.Kind != k {
					t.Errorf("%s is of the kind %q (%s), want %q", s.Name, s.Kind, s.Subtype, k)
				}
			}
			first := page.Stars[0]
			t.Logf("%d of %d (capped %t); first %q (%s) at %g ly", len(page.Stars), page.Total, page.TotalIsCapped,
				first.Name, first.Subtype, first.DistanceLY)
		})
	}
}

// TestLiveMalformedRequestIsCaught sends, raw, a search for Interstellar
// Factors within 15 ly of Sol with its services filter in the wrong shape.
// Spansh must either refuse it or answer with rows that verification
// rejects. The game removed that service, and the domain no longer has it,
// so the rows are verified against the Record Cleaner search from Sol, which
// asks for more distance and a service no station of Sol offers: rows of a
// filter Spansh ignored fail it as they failed the old search.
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
	q, err := recordCleanerQuery().Normalize()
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

// TestLiveSearchAdditions checks this cycle's additions against the real
// Spansh: the volcanism and atmosphere lists and filters, the station name
// lookup and a search by name, a search kept inside the reference system for
// each kind, the faction state None, and what the find_bodies description
// says of a landable body's atmosphere. Each subtest calls liveClient, so
// each has its own time limit.
func TestLiveSearchAdditions(t *testing.T) {
	skipUnlessLive(t)
	for _, c := range []struct {
		name  string
		field listField
		want  []string
	}{
		{"volcanism_list", fieldVolcanism, append([]string{"No volcanism"}, waterGeysers...)},
		{"atmosphere_list", fieldAtmosphere, []string{noAtmosphere, "Ammonia", "Thin Ammonia", "Thick Ammonia"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			client, _, ctx := liveClient(t)
			list, err := client.list(ctx, c.field)
			if err != nil {
				t.Fatal(err)
			}
			for _, s := range c.want {
				if !slices.Contains(list, s) {
					t.Errorf("%s: %q is not in Spansh's list %q", c.field, s, list)
				}
			}
			t.Logf("%s: %d values", c.field, len(list))
		})
	}
	for _, c := range []struct {
		name  string
		query search.BodyQuery
	}{
		{"volcanism_search", volcanismAndAtmosphereQuery()},
		{"atmosphere_search", search.BodyQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3, Atmospheres: []string{"Thin Ammonia"},
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			page, err := svc.Bodies(ctx, c.query)
			if err != nil {
				t.Fatalf("Bodies: %v", err)
			}
			if len(page.Bodies) == 0 {
				t.Fatal("no rows")
			}
			first := page.Bodies[0]
			t.Logf("%d of %d (capped %t); first %q in %s at %g ly: volcanism %q, atmosphere %q",
				len(page.Bodies), page.Total, page.TotalIsCapped, first.Name, first.SystemName, first.DistanceLY,
				first.Volcanism, first.Atmosphere)
		})
	}
	t.Run("station_name_lookup", func(t *testing.T) {
		client, _, ctx := liveClient(t)
		found, err := client.FindStationNames(ctx, "jameson memorial")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(found, "Jameson Memorial") {
			t.Errorf("Jameson Memorial is not among the %d names", len(found))
		}
		t.Logf("%d names; Jameson Memorial at %d", len(found), slices.Index(found, "Jameson Memorial"))
	})
	t.Run("station_name_lookup_none", func(t *testing.T) {
		client, _, ctx := liveClient(t)
		found, err := client.FindStationNames(ctx, "zzzqqqx")
		if err != nil || len(found) != 0 {
			t.Errorf("FindStationNames = %d names, %v; want no names and no error", len(found), err)
		}
	})
	t.Run("station_named", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Stations(ctx, stationsNamedQuery())
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if len(page.Stations) == 0 || page.Stations[0].Name != "Jameson Memorial" {
			t.Fatalf("%d rows, want Jameson Memorial", len(page.Stations))
		}
		t.Logf("%d of %d; %q in %s", len(page.Stations), page.Total, page.Stations[0].Name, page.Stations[0].SystemName)
	})
	for _, c := range inSolSearches {
		t.Run(c.name, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			rows, err := c.run(ctx, svc)
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			if len(rows) == 0 {
				t.Fatal("no rows")
			}
			for i, p := range rows {
				if math.Abs(p.distanceLY) > 0.001 {
					t.Errorf("row %d, in %s, is %g ly away, want 0 to within 0.001", i, p.system, p.distanceLY)
				}
			}
			t.Logf("rows at %+v", rows)
		})
	}
	t.Run("faction_state_none", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Systems(ctx, search.SystemQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 25, Limit: 3, FactionStates: []string{"None"},
		})
		if err != nil {
			t.Fatalf("Systems: %v", err)
		}
		if len(page.Systems) == 0 {
			t.Fatal("no rows")
		}
		t.Logf("%d of %d (capped %t); first %q at %g ly", len(page.Systems), page.Total, page.TotalIsCapped,
			page.Systems[0].Name, page.Systems[0].DistanceLY)
	})
	t.Run("landable_atmospheres", func(t *testing.T) {
		// A body that can be landed on has no atmosphere or a thin one: no
		// landable body within 200 ly has any other.
		client, svc, ctx := liveClient(t)
		atmospheres, err := client.list(ctx, fieldAtmosphere)
		if err != nil {
			t.Fatal(err)
		}
		var others []string
		for _, a := range atmospheres {
			if a != noAtmosphere && !strings.HasPrefix(a, "Thin") && !strings.HasPrefix(a, "Hot thin") {
				others = append(others, a)
			}
		}
		if len(others) == 0 {
			t.Fatalf("no atmosphere of the %d is thick or plain; the test proves nothing", len(atmospheres))
		}
		page, err := svc.Bodies(ctx, search.BodyQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 200, Landable: landable(true), Limit: 3, Atmospheres: others,
		})
		if err != nil {
			t.Fatalf("Bodies: %v", err)
		}
		if len(page.Bodies) > 0 {
			t.Fatalf("%d of %d rows, first %q with %q; want none", len(page.Bodies), page.Total,
				page.Bodies[0].Name, page.Bodies[0].Atmosphere)
		}
		t.Logf("none of %d atmospheres on a landable body", len(others))
	})
}

// TestLiveStationNameList checks that Spansh's station name filter takes a
// list and answers for every name in it, in one search: the filter holds two
// real station names of Sol, and the answer must hold a station of each and
// pass verification. Service sends a list only for the spellings of one
// name, which the real data has never been seen to hold (probes, section 15),
// so the query is built with its spellings set, as the adapter receives it.
func TestLiveStationNameList(t *testing.T) {
	client, _, ctx := liveClient(t)
	names := []string{"Abraham Lincoln", "Galileo"}
	q, err := search.StationQuery{
		ReferenceSystem: "Sol", StationName: names[0], StationSpellings: names, Limit: 3,
	}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	p, err := client.Stations(ctx, q)
	if err != nil {
		t.Fatalf("Stations: %v", err)
	}
	p.Page, p.Limit = q.Page, q.Limit
	if err := search.VerifyStations(q, p); err != nil {
		t.Errorf("the answer does not pass verification: %v", err)
	}
	for _, name := range names {
		if !slices.ContainsFunc(p.Stations, func(s search.Station) bool { return s.Name == name }) {
			t.Errorf("no station named %q among %d rows: the filter did not answer for every name", name, len(p.Stations))
		}
	}
	t.Logf("%d rows of %d", len(p.Stations), p.Total)
}

// TestLiveDistanceMatchesSpansh checks Service.Distance against Spansh's own
// figure. A system search reports each row's distance from its reference
// system; for the systems within 10 ly of Sol, and of Colonia, that figure
// must equal, to within 0.01 ly, the distance Service.Distance works out from
// the reference system to the row's system. Colonia is there because its
// coordinates are large, which is where arithmetic would lose precision.
//
// A row's name goes back through the lookup, which is fuzzy: a junk system
// near Sol may not come back by its own name. Such a row is skipped, and the
// subtest fails only when fewer than two rows could be compared. The
// reference system's own row, at 0 ly, is not counted.
func TestLiveDistanceMatchesSpansh(t *testing.T) {
	skipUnlessLive(t)
	for _, c := range []struct{ name, reference string }{
		{"near_sol", "Sol"},
		{"near_colonia", "Colonia"},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			page, err := svc.Systems(ctx, search.SystemQuery{ReferenceSystem: c.reference, MaxDistanceLY: 10, Limit: 4})
			if err != nil {
				t.Fatalf("Systems: %v", err)
			}
			compared := 0
			for _, row := range page.Systems {
				if row.Name == page.Reference.Name {
					continue
				}
				d, err := svc.Distance(ctx, search.DistanceQuery{From: c.reference, To: row.Name})
				var unknown *search.UnknownSystemError
				if errors.As(err, &unknown) {
					t.Logf("skipped %q: the lookup returned %q", row.Name, unknown.Candidates)
					continue
				}
				if err != nil {
					t.Fatalf("Distance to %q: %v", row.Name, err)
				}
				if math.Abs(d.LY-row.DistanceLY) > 0.01 {
					t.Errorf("%s to %s: Service.Distance gives %.4f ly, Spansh's search %.4f ly; want them within 0.01",
						c.reference, row.Name, d.LY, row.DistanceLY)
				}
				compared++
				t.Logf("%s to %s: %.4f ly by Service.Distance, %.4f ly by Spansh's search", c.reference, d.To.Name, d.LY, row.DistanceLY)
			}
			if compared < 2 {
				t.Fatalf("%d of %d rows compared, want at least 2", compared, len(page.Systems))
			}
		})
	}
}

// TestLiveFactions checks the searches by a minor faction against the real
// Spansh: the faction name lookup, a name it does not know, a faction state
// asked beside a faction present, a faction that must be absent, which the
// server leaves out itself, and every faction of one system. Every call
// names Sol and Mother Gaia, a faction of the game's own story. Each subtest
// calls liveClient, so each has its own time limit.
func TestLiveFactions(t *testing.T) {
	skipUnlessLive(t)
	const faction = "Mother Gaia"
	t.Run("name_lookup", func(t *testing.T) {
		client, _, ctx := liveClient(t)
		found, err := client.FindFactionNames(ctx, "mother gaia")
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(found, faction) {
			t.Errorf("%s is not among the %d names", faction, len(found))
		}
		t.Logf("%d names; %s at %d", len(found), faction, slices.Index(found, faction))
	})
	t.Run("name_lookup_none", func(t *testing.T) {
		client, _, ctx := liveClient(t)
		found, err := client.FindFactionNames(ctx, "zzzqqqx")
		if err != nil || len(found) != 0 {
			t.Errorf("FindFactionNames = %d names, %v; want no names and no error", len(found), err)
		}
	})
	t.Run("unknown_name_is_refused", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		const misspelt = "Mother Gaya"
		_, err := svc.Systems(ctx, search.SystemQuery{ReferenceSystem: "Sol", Limit: 3, FactionsPresent: []string{misspelt}})
		var unknown *search.UnknownNameError
		if !errors.As(err, &unknown) {
			t.Fatalf("error = %v, want an *search.UnknownNameError", err)
		}
		if unknown.Vocabulary != search.VocabFaction {
			t.Errorf("Vocabulary = %q, want %q", unknown.Vocabulary, search.VocabFaction)
		}
		if !slices.Contains(unknown.Suggestions, faction) {
			t.Errorf("suggestions %q lack %s", unknown.Suggestions, faction)
		}
		t.Logf("suggestions %q", unknown.Suggestions)
	})
	t.Run("state_beside_name", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		// The faction must be in the state itself, so its state in the first
		// system it is in is asked for.
		page, err := svc.Systems(ctx, search.SystemQuery{ReferenceSystem: "Sol", Limit: 3, FactionsPresent: []string{faction}})
		if err != nil {
			t.Fatalf("Systems: %v", err)
		}
		if len(page.Systems) == 0 || len(page.Systems[0].Factions) == 0 {
			t.Fatal("no row that shows the faction")
		}
		page, err = svc.Systems(ctx, search.SystemQuery{
			ReferenceSystem: "Sol", Limit: 3, FactionStates: []string{page.Systems[0].Factions[0].State}, FactionsPresent: []string{faction},
		})
		if err != nil {
			t.Fatalf("Systems: %v", err)
		}
		if len(page.Systems) == 0 {
			t.Fatal("no rows")
		}
		first := page.Systems[0]
		t.Logf("%d of %d (capped %t); first %q at %g ly, factions %+v (%d more)", len(page.Systems), page.Total,
			page.TotalIsCapped, first.Name, first.DistanceLY, first.Factions, first.FactionsOmitted)
	})
	t.Run("absent", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Systems(ctx, search.SystemQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 15, Limit: 10, FactionsAbsent: []string{faction},
		})
		if err != nil {
			t.Fatalf("Systems: %v", err)
		}
		if page.Absent == nil || page.Absent.Scanned == 0 {
			t.Fatalf("absent %+v: no rows looked at", page.Absent)
		}
		for i, s := range page.Systems {
			if s.Name == "Sol" {
				t.Errorf("row %d is Sol, where %s is present", i, faction)
			}
		}
		if len(page.Systems)+page.Absent.Dropped != page.Absent.Scanned {
			t.Errorf("%d rows shown and %d left out, but %d looked at", len(page.Systems), page.Absent.Dropped, page.Absent.Scanned)
		}
		t.Logf("%d shown, %d left out, %d looked at, of %d (capped %t)", len(page.Systems), page.Absent.Dropped,
			page.Absent.Scanned, page.Total, page.TotalIsCapped)
	})
	t.Run("system_factions", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		got, err := svc.SystemFactions(ctx, "Sol")
		if err != nil {
			t.Fatalf("SystemFactions: %v", err)
		}
		if len(got.Factions) == 0 {
			t.Fatal("no factions")
		}
		if !slices.ContainsFunc(got.Factions, got.ControlledBy) {
			t.Errorf("the controlling faction %q is not among the %d factions", got.ControllingFaction, len(got.Factions))
		}
		t.Logf("%d factions; controlled by %q; record of %s", len(got.Factions), got.ControllingFaction,
			got.UpdatedAt.Format(time.RFC3339))
	})
}

// TestLiveRareGoods runs the recorded rare goods search, a rare goods search
// joined with a station filter, and a search for one rare good by name,
// against the real Spansh through search.Service, each with a page of 3. The
// rare goods search must pass verification and return rows, each with the
// rare goods that come from it. The search for the stations within 100 ly of
// Sol that rare goods come from and that have a black market must pass
// verification, which checks the service on every row, and each row must list
// a rare good; a day with no such station is logged. The search for
// Lavian Brandy, to buy from Sol nearest first, must pass verification, and
// each row's offer must be marked rare; a day on which no station lists a
// supply within the age limit is a correct empty answer, and is logged. It
// also logs, without asserting, how many stations a search to sell Lavian
// Brandy finds with the default types, which the tool's description speaks
// of.
func TestLiveRareGoods(t *testing.T) {
	skipUnlessLive(t)
	t.Run("RareGoodsNearSol", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Stations(ctx, rareGoodsNearSol())
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if len(page.Stations) == 0 {
			t.Fatal("no rows")
		}
		for i, s := range page.Stations {
			if len(s.RareGoods) == 0 {
				t.Errorf("row %d (%s) lists no rare good", i, s.Name)
			}
			var goods []string
			for _, o := range s.RareGoods {
				goods = append(goods, fmt.Sprintf("%s (supply %d, %d cr)", o.Commodity, o.Supply, o.BuyPrice))
			}
			t.Logf("row %d: %s in %s at %g ly, market data from %s: %s, %d left out", i, s.Name, s.SystemName,
				s.DistanceLY, s.MarketUpdatedAt.Format(time.RFC3339), strings.Join(goods, ", "), s.RareGoodsOmitted)
		}
		t.Logf("%d of %d (capped %t)", len(page.Stations), page.Total, page.TotalIsCapped)
	})
	t.Run("RareGoodsWithABlackMarket", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Stations(ctx, search.StationQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 100, HomeRareGoods: true,
			Services: []search.StationService{search.ServiceBlackMarket}, Limit: 3,
		})
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if len(page.Stations) == 0 {
			t.Log("no rows: no station within 100 ly has both a rare good of its own and a black market")
		}
		for i, s := range page.Stations {
			if len(s.RareGoods) == 0 {
				t.Errorf("row %d (%s) lists no rare good", i, s.Name)
			}
			t.Logf("row %d: at %g ly, %d rare goods, %d services, market data from %s", i, s.DistanceLY, len(s.RareGoods),
				len(s.Services), s.MarketUpdatedAt.Format(time.RFC3339))
		}
		t.Logf("%d of %d (capped %t)", len(page.Stations), page.Total, page.TotalIsCapped)
	})
	t.Run("BuyLavianBrandy", func(t *testing.T) {
		_, svc, ctx := liveClient(t)
		page, err := svc.Stations(ctx, search.StationQuery{
			ReferenceSystem: "Sol", Sort: nearestStations, Limit: 3,
			Market: &search.MarketFilter{Commodity: "Lavian Brandy", Side: search.SideBuy},
		})
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		if len(page.Stations) == 0 {
			t.Logf("no rows: no station lists a supply of Lavian Brandy within %d days", search.DefaultMarketMaxAgeDays)
		}
		for i, s := range page.Stations {
			if !s.Market.Rare {
				t.Errorf("row %d (%s): offer %+v is not marked rare", i, s.Name, *s.Market)
			}
			t.Logf("row %d: %s in %s at %g ly, home station %t, supply %d at %d cr, market data from %s", i, s.Name,
				s.SystemName, s.DistanceLY, s.Market.HomeStation, s.Market.Supply, s.Market.BuyPrice,
				s.MarketUpdatedAt.Format(time.RFC3339))
		}

		page, err = svc.Stations(ctx, search.StationQuery{
			ReferenceSystem: "Sol", MaxAgeDays: search.MaxAgeDaysLimit, Limit: 3,
			Market: &search.MarketFilter{Commodity: "Lavian Brandy", Side: search.SideSell},
		})
		if err != nil {
			t.Fatalf("Stations, to sell: %v", err)
		}
		t.Logf("to sell, with the default types and a demand of at least %d: %d stations (capped %t)",
			search.DefaultMinDemand, page.Total, page.TotalIsCapped)
	})
}

// TestLiveStationMarket asks the two recorded station market searches of the
// real Spansh, through search.Service: the market of Daedalus and of Abraham
// Lincoln, from Sol, with neither switch. Each must pass verification, which
// the service runs, and give the station of that name in Sol. It logs, as
// counts only, the entries listed, those for sale or wanted, the prohibited
// goods and the other stations of the name, and asserts no count: what
// Spansh holds changes from day to day.
func TestLiveStationMarket(t *testing.T) {
	skipUnlessLive(t)
	for _, c := range stationMarketCases {
		t.Run(c.name, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			got, err := svc.StationMarket(ctx, c.query)
			if err != nil {
				t.Fatalf("StationMarket: %v", err)
			}
			s := got.Station
			if s.Name != c.query.StationName || s.SystemName != "Sol" {
				t.Errorf("station %q in %q, want %q in Sol", s.Name, s.SystemName, c.query.StationName)
			}
			t.Logf("%d entries listed, %d for sale or wanted, %d neither; %d prohibited goods (%d left out); %d other stations of the name",
				got.Total+got.NotTraded, got.Total, got.NotTraded, len(s.ProhibitedCommodities), s.ProhibitedCommoditiesOmitted, got.OthersNamed)
		})
	}
}

// TestLiveCarrierDockingAccess fetches Spansh's list of fleet carrier docking
// accesses, which the adapter itself never reads, and fails on a value of it
// the mapping lacks; a mapped value the list lacks is only logged, since
// Spansh has been seen to drop a value no record holds. It then asks, through
// search.Service and with no list of accesses, for 25 stations within 20 ly of
// Colonia that offer repair, fleet carriers included: the page must hold a
// fleet carrier and one whose access is known, so that a key Spansh renames is
// noticed. It logs counts only, never a station's name.
func TestLiveCarrierDockingAccess(t *testing.T) {
	c, svc, ctx := liveClient(t)

	field := listField{dir: stationFieldValuesPath, name: "carrier_docking_access"}
	var raw json.RawMessage
	if err := c.http.GetJSON(ctx, c.base+field.path(), &raw); err != nil {
		t.Fatalf("%s list: %v", field, err)
	}
	list, err := decodeValueList(raw, field)
	if err != nil {
		t.Fatalf("%s list: %v", field, err)
	}
	unmapped := unmappedBy(dockingAccessesByName)(list)
	for _, v := range unmapped {
		t.Errorf("Spansh lists the docking access %q, which the server does not map", v)
	}
	for _, name := range mapValues(dockingAccessNames) {
		if !slices.Contains(list, name) {
			t.Logf("the mapped value %q is not in Spansh's list", name)
		}
	}
	t.Logf("carrier_docking_access: %d values, %d not mapped", len(list), len(unmapped))

	page, err := svc.Stations(ctx, search.StationQuery{
		ReferenceSystem: "Colonia", MaxDistanceLY: 20, Limit: 25,
		Services:             []search.StationService{search.ServiceRepair},
		IncludeFleetCarriers: true,
	})
	if err != nil {
		t.Fatalf("Stations: %v", err)
	}
	counts := map[search.CarrierDockingAccess]int{}
	carriers := 0
	for _, s := range page.Stations {
		if s.Class == search.ClassFleetCarrier {
			carriers++
			counts[s.DockingAccess()]++
		}
	}
	var words []string
	for _, a := range search.AllCarrierDockingAccesses() {
		words = append(words, fmt.Sprintf("%s %d", a, counts[a]))
	}
	t.Logf("%d rows, %d fleet carriers: %s", len(page.Stations), carriers, strings.Join(words, ", "))
	switch {
	case carriers == 0:
		t.Error("no fleet carrier on the page")
	case counts[search.DockingUnknown] == carriers:
		t.Error("no fleet carrier on the page has a known docking access")
	}
}

// TestLiveBodyNames checks the body name lookup against the real Spansh: it
// finds Mercury with its id and Shinrarta Dezhra A 1 with its spelling, and
// nothing for a made-up name; and a station search by Mercury's body passes
// verification, every row on Mercury.
func TestLiveBodyNames(t *testing.T) {
	c, svc, ctx := liveClient(t)
	for given, want := range map[string]string{"mercury": "Mercury", "shinrarta dezhra a 1": "Shinrarta Dezhra A 1"} {
		found, err := c.FindBodies(ctx, given)
		if err != nil {
			t.Fatalf("%s: %v", given, err)
		}
		if !slices.ContainsFunc(found, func(b search.NamedBody) bool { return b.Name == want && b.ID > 0 }) {
			t.Errorf("%s: %v lacks %s", given, found, want)
		}
		t.Logf("%s: %d bodies", given, len(found))
	}
	const madeUp = "zzqqxxyyqq"
	if found, err := c.FindBodies(ctx, madeUp); err != nil || len(found) != 0 {
		t.Errorf("%s: %v, %v; want no bodies", madeUp, found, err)
	}
	page, err := svc.Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", BodyName: "mercury", Limit: 3})
	if err != nil {
		t.Fatalf("Stations: %v", err)
	}
	if len(page.Stations) == 0 {
		t.Error("no station on Mercury")
	}
	for i, s := range page.Stations {
		if s.Body != "Mercury" || !s.Planetary {
			t.Errorf("row %d (%s) is on %q, planetary %t", i, s.Name, s.Body, s.Planetary)
		}
	}
	t.Logf("%d of %d stations on Mercury", len(page.Stations), page.Total)
}

// TestLiveRowFilters checks the filters on what a row shows against the real
// Spansh through search.Service, which verifies every row. Each recorded
// search must return rows. The others hold the shapes together with a filter
// they were not measured with: a price beside a station's name, for a
// commodity and for a ship, a module at the stations of no allegiance, and a
// rare good by its supply; and, of a system, a faction by its name, its state
// and its influence, a controlling faction in a state, a most of an influence,
// and the two sides of a limit of a control figure. Each of those must pass
// verification; none fails for having no row, and it logs the count. A subtest calls liveClient, so
// each has its own time limit.
func TestLiveRowFilters(t *testing.T) {
	skipUnlessLive(t)
	for _, c := range rowFilterCases {
		t.Run(c.golden, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			rows, err := c.run(ctx, svc)
			if err != nil {
				t.Fatal(err)
			}
			if rows == 0 {
				t.Error("no rows")
			}
			t.Logf("%d rows", rows)
		})
	}
	// ask runs q from Sol with a page of 3.
	ask := func(t *testing.T, q search.StationQuery) []search.Station {
		t.Helper()
		_, svc, ctx := liveClient(t)
		q.ReferenceSystem, q.Limit = "Sol", 3
		page, err := svc.Stations(ctx, q)
		if err != nil {
			t.Fatalf("Stations: %v", err)
		}
		t.Logf("%d of %d (capped %t)", len(page.Stations), page.Total, page.TotalIsCapped)
		return page.Stations
	}
	// atANamedStation asks q, and then the same of the first station found.
	atANamedStation := func(t *testing.T, q search.StationQuery) {
		rows := ask(t, q)
		if len(rows) == 0 {
			t.Log("no station to name")
			return
		}
		q.StationName = rows[0].Name
		ask(t, q)
	}
	t.Run("AMarketAtANamedStation", func(t *testing.T) {
		atANamedStation(t, search.StationQuery{MaxDistanceLY: 50,
			Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinPrice: ptr(50000)}})
	})
	t.Run("AShipAtANamedStation", func(t *testing.T) {
		atANamedStation(t, search.StationQuery{MaxDistanceLY: 50, Ships: []string{"Python"}, MaxShipPrice: ptr(60000000)})
	})
	t.Run("AModuleAtAnIndependentStation", func(t *testing.T) {
		ask(t, search.StationQuery{MaxDistanceLY: 50, Allegiances: []search.Allegiance{search.AllegianceIndependent},
			Modules: []search.ModuleFilter{{Name: "Pulse Laser", Class: ptr(1), Rating: "F", MaxPrice: ptr(2100)}}})
	})
	t.Run("ASupplyOfARareGood", func(t *testing.T) {
		for _, s := range ask(t, search.StationQuery{HomeRareGoods: true, RareGood: &search.RareGoodFilter{MinQuantity: 1, MaxPrice: ptr(search.MaxPriceCR)}}) {
			t.Logf("%s: %+v", s.Name, s.RareGoods)
		}
	})

	// systems runs q from Sol with a page of 3.
	systems := func(t *testing.T, q search.SystemQuery) search.SystemPage {
		t.Helper()
		_, svc, ctx := liveClient(t)
		q.ReferenceSystem, q.Limit = "Sol", 3
		page, err := svc.Systems(ctx, q)
		if err != nil {
			t.Fatalf("Systems: %v", err)
		}
		t.Logf("%d of %d (capped %t)", len(page.Systems), page.Total, page.TotalIsCapped)
		return page
	}
	// aStrongFaction is the conditions of the recorded search one_faction.
	aStrongFaction := search.SystemQuery{MaxDistanceLY: 60, FactionStates: []string{"None"},
		FactionGovernments:         []search.Government{search.GovernmentCorporate, search.GovernmentDemocracy},
		MinFactionInfluencePercent: ptr(40.0)}
	t.Run("AFactionByNameStateAndInfluence", func(t *testing.T) {
		found := systems(t, aStrongFaction)
		if len(found.Systems) == 0 {
			t.Log("no faction to name")
			return
		}
		f := found.Systems[0].Factions[0]
		systems(t, search.SystemQuery{MaxDistanceLY: 60, FactionsPresent: []string{f.Name}, FactionStates: []string{f.State},
			MinFactionInfluencePercent: ptr(math.Floor(f.Influence * 100))})
	})
	t.Run("AControllingFactionInAState", func(t *testing.T) {
		found := systems(t, aStrongFaction)
		if len(found.Systems) == 0 {
			t.Log("no faction to name")
			return
		}
		name := found.Systems[0].ControllingFaction
		controlled := systems(t, search.SystemQuery{MaxDistanceLY: 60, ControllingFaction: name})
		if len(controlled.Systems) == 0 || len(controlled.Systems[0].Factions) == 0 {
			t.Log("no row that shows the faction in control")
			return
		}
		systems(t, search.SystemQuery{MaxDistanceLY: 60, ControllingFaction: name,
			FactionStates: []string{controlled.Systems[0].Factions[0].State}})
	})
	t.Run("AnInfluenceAtMost", func(t *testing.T) {
		systems(t, search.SystemQuery{MaxDistanceLY: 60, MaxFactionInfluencePercent: ptr(5.0)})
	})
	t.Run("AControlFigureAtMost", func(t *testing.T) {
		// Every controlled system has the figure, so the two sides of a limit
		// hold them all, a system at the limit itself on both.
		controlled := search.SystemQuery{MaxDistanceLY: 60, PowerStates: []search.PowerState{
			search.PowerStateExploited, search.PowerStateFortified, search.PowerStateStronghold}}
		most, least := controlled, controlled
		most.MaxPowerControlPercent, least.MinPowerControlPercent = ptr(25.0), ptr(25.0)
		all, below, above := systems(t, controlled), systems(t, most), systems(t, least)
		if below.Total+above.Total < all.Total {
			t.Errorf("%d at most 25 percent and %d at least, of %d controlled systems; want every one in one of the two",
				below.Total, above.Total, all.Total)
		}
	})
}

// TestLiveSortableFields compares each recorded list of the fields Spansh can
// sort a kind of search by with Spansh's of today, in a subtest named for the
// kind. A field an order uses that is gone fails it: every search by that order
// is refused. A new field, which needs an order or a reason in
// docs/features.md, and a field with a reason that is gone are logged.
func TestLiveSortableFields(t *testing.T) {
	skipUnlessLive(t)
	for _, kind := range sortedKinds() {
		t.Run(kind.list.kind, func(t *testing.T) {
			c, _, ctx := liveClient(t)
			today, err := c.sortable(ctx, kind.list)
			if err != nil {
				t.Fatal(err)
			}
			failures, notes := compareSortable(recordedSortableFields(t, kind.list), today, kind.used())
			for _, f := range failures {
				t.Errorf("%s: %s", kind.list, f)
			}
			for _, n := range notes {
				t.Logf("%s: %s", kind.list, n)
			}
			t.Logf("%s: %d fields, %d of them used by an order", kind.list, len(today), len(kind.used()))
		})
	}
}

// TestLiveSortedSystems runs a system search from Sol by one order of each kind
// of value, and by distance, farthest first, against the real Spansh through
// search.Service: each must pass the service's own check of the order and have a
// row, and each but the one by distance a row with a value. The first asks for a
// page of 25, so that systems no Power controls, which have no value and must
// stand last, can be among its rows. It logs how many rows have a value, and the
// first and last of them.
func TestLiveSortedSystems(t *testing.T) {
	skipUnlessLive(t)
	byNumber := sortedFromSol(11, search.SystemOrderPowerUndermining, search.SortAscending)
	byNumber.Limit = 25
	for _, c := range []struct {
		name  string
		query search.SystemQuery
	}{
		{"by_a_number", byNumber},
		{"by_a_word", sortedFromSol(15, search.SystemOrderGovernment, search.SortAscending)},
		{"by_a_list", sortedFromSol(20, search.SystemOrderPowers, search.SortDescending)},
		{"by_a_time", sortedFromSol(50, search.SystemOrderUpdatedAt, search.SortDescending)},
		{"by_distance_farthest_first", sortedFromSol(20, search.SystemOrderDistance, search.SortDescending)},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			page, err := svc.Systems(ctx, c.query)
			if err != nil {
				t.Fatalf("Systems: %v", err)
			}
			if len(page.Systems) == 0 {
				t.Fatal("no rows")
			}
			var values []search.SortValue
			for _, s := range page.Systems {
				if !s.SortValue.IsNone() {
					values = append(values, s.SortValue)
				}
			}
			t.Logf("%d of %d (capped %t); from %g ly to %g ly", len(page.Systems), page.Total, page.TotalIsCapped,
				page.Systems[0].DistanceLY, page.Systems[len(page.Systems)-1].DistanceLY)
			if c.query.Sort.By == search.SystemOrderDistance {
				if len(values) != 0 {
					t.Errorf("%d rows have a value to sort by, want none by distance", len(values))
				}
				return
			}
			if len(values) == 0 {
				t.Fatalf("no row has a value for %s", c.query.Sort.By)
			}
			t.Logf("%d rows have a value for %s, from %s to %s", len(values), c.query.Sort.By, values[0], values[len(values)-1])
		})
	}
}

// TestLiveSortedStations asks the real Spansh for each recorded search by an
// order again, on the real clock, through search.Service: each must pass the
// service's check of its filters, its visit limits and its order, and have a
// row, the first of them with a value, but for the search by price, which gives
// none. It logs how many rows have a value, and neither a value nor a name,
// since a player may have chosen either.
func TestLiveSortedStations(t *testing.T) {
	skipUnlessLive(t)
	for _, c := range sortedStationCases {
		t.Run(c.golden, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			page, err := svc.Stations(ctx, c.query)
			if err != nil {
				t.Fatalf("Stations: %v", err)
			}
			if len(page.Stations) == 0 {
				t.Fatal("no rows")
			}
			first := page.Stations[0].SortValue
			if byPrice := c.query.Sort.By == search.SortPrice; first.IsNone() != byPrice {
				t.Errorf("the first row has a value to sort by: %t", !first.IsNone())
			}
			valued := 0
			for _, s := range page.Stations {
				if !s.SortValue.IsNone() {
					valued++
				}
			}
			t.Logf("%d of %d (capped %t); %d rows have a value for %s", len(page.Stations), page.Total, page.TotalIsCapped, valued, c.query.Sort.By)
		})
	}
}

// TestLiveSortedBodies runs seven searches from Sol within 100 ly by an order,
// one of each kind of value, with a page of 25, against the real Spansh through
// search.Service: bodies by a figure of their rings, by an angle, by a word, by a
// time, by a count of a named entry and, deep in the list, by a share, which
// Spansh orders rounded; and stars by a count in their rings. Each must pass the
// service's own check of the order and have rows, the first with a value. It
// logs how many rows have a value, and the first and last of them.
func TestLiveSortedBodies(t *testing.T) {
	skipUnlessLive(t)
	bodies := func(by search.BodyOrder, d search.SortDirection, name string) func(context.Context, *search.Service) ([]search.SortValue, error) {
		q := bodiesFromSol(100, 25, bodiesBy(by, d, name))
		if by == search.BodyOrderMaterialPercent {
			q.Landable, q.Page = landable(true), 80
		}
		return func(ctx context.Context, svc *search.Service) ([]search.SortValue, error) {
			page, err := svc.Bodies(ctx, q)
			var values []search.SortValue
			for _, b := range page.Bodies {
				values = append(values, b.SortValue)
			}
			return values, err
		}
	}
	for _, c := range []struct {
		name string
		run  func(context.Context, *search.Service) ([]search.SortValue, error)
	}{
		{"bodies_by_ring_inner_radius_km", bodies(search.BodyOrderRingInnerRadius, search.SortAscending, "")},
		{"bodies_by_axis_tilt_deg", bodies(search.BodyOrderAxisTilt, search.SortAscending, "")},
		{"bodies_by_volcanism", bodies(search.BodyOrderVolcanism, search.SortAscending, "")},
		{"bodies_by_signals_updated_at", bodies(search.BodyOrderSignalsUpdatedAt, search.SortDescending, "")},
		{"bodies_by_signals_of_kind", bodies(search.BodyOrderSignalsOfKind, search.SortDescending, miningLocation)},
		{"landable_bodies_by_material_percent_page_80", bodies(search.BodyOrderMaterialPercent, search.SortDescending, "Iron")},
		{"stars_by_ring_hotspots", func(ctx context.Context, svc *search.Service) ([]search.SortValue, error) {
			q := painiteStars()
			q.Limit = 25
			page, err := svc.Stars(ctx, q)
			var values []search.SortValue
			for _, s := range page.Stars {
				values = append(values, s.SortValue)
			}
			return values, err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			_, svc, ctx := liveClient(t)
			values, err := c.run(ctx, svc)
			if err != nil {
				t.Fatalf("the search: %v", err)
			}
			if len(values) == 0 {
				t.Fatal("no rows")
			}
			if values[0].IsNone() {
				t.Error("the first row has no value to sort by")
			}
			valued := slices.DeleteFunc(slices.Clone(values), search.SortValue.IsNone)
			if len(valued) > 0 {
				t.Logf("%d rows, %d with a value, from %s to %s", len(values), len(valued), valued[0], valued[len(valued)-1])
			}
		})
	}
}
