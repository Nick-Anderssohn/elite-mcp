package spansh

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// criminalSurfaceSinceSentAt is the clock the tests of the recorded search
// by government, station type and record time run on: the time it was sent
// to Spansh, as the manifest's note gives it. Its window starts after the
// set's recorded_at, so a clock of recorded_at would hold no row of it.
var criminalSurfaceSinceSentAt = time.Date(2026, 12, 13, 13, 8, 15, 0, time.UTC)

// criminalSurfaceSinceQuery is the recorded search by government, station
// type and record time: the stations within 60 ly of Sol of the government
// criminal, of the types planetary_outpost and planetary_port, whose record
// was updated since 2026-12-09T00:00:00Z, with a page of 3. Its golden body
// and answer are requests/stations/criminal_surface_since.json and
// responses/stations/criminal_surface_since.json. It is not in stationCases,
// whose tests run on the set's recorded_at.
func criminalSurfaceSinceQuery() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 60, Limit: 3,
		Governments:  []search.Government{search.GovernmentCriminal},
		StationTypes: []search.StationType{search.StationTypePlanetaryOutpost, search.StationTypePlanetaryPort},
		UpdatedAfter: time.Date(2026, 12, 9, 0, 0, 0, 0, time.UTC),
	}
}

// holdLists makes r's client hold, at the path of each field of edits, the
// recorded lists of that path with each field's edit applied, as if Spansh
// had answered so; no request is then made for that path. It is how a test
// gives a whole search a list Spansh has not been recorded answering.
func holdLists(t *testing.T, r replay, edits map[listField]func([]string) []string) {
	t.Helper()
	byPath := map[string]map[listField][]string{}
	for f, edit := range edits {
		lists, ok := byPath[f.path()]
		if !ok {
			var err error
			if lists, err = decodeValueLists(readFile(t, listFile(t, f)), fieldsAt(f.path())); err != nil {
				t.Fatal(err)
			}
			byPath[f.path()] = lists
		}
		lists[f] = edit(slices.Clone(lists[f]))
	}
	for path, lists := range byPath {
		if _, err := r.client.lists.get(context.Background(), path, func(context.Context) (map[listField][]string, error) {
			return lists, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
}

// adding returns an edit that adds v at the end of a list.
func adding(v string) func([]string) []string {
	return func(list []string) []string { return append(list, v) }
}

// dropping returns an edit that removes v from a list, failing the test when
// the list does not hold it, since the test would then prove nothing.
func dropping(t *testing.T, v string) func([]string) []string {
	return func(list []string) []string {
		if !slices.Contains(list, v) {
			t.Fatalf("the recorded list %q lacks %q; the test proves nothing", list, v)
		}
		return slices.DeleteFunc(list, func(s string) bool { return s == v })
	}
}

// TestGovernmentNames checks the government mapping: every government of the
// domain has a Spansh name in the recorded list, criminal maps to Anarchy
// alone, no value is anarchy and no Spansh name is Criminal, each other name
// is the value's words with capitals and spaces, and every value of the
// recorded list is mapped.
func TestGovernmentNames(t *testing.T) {
	list := recordedList(t, fieldGovernment)
	namesMapped(t, search.AllGovernments(), governmentNames, list)
	if got := governmentNames[search.GovernmentCriminal]; got != "Anarchy" {
		t.Errorf("criminal maps to %q, want Anarchy", got)
	}
	if got := governmentsByName["Anarchy"]; got != search.GovernmentCriminal {
		t.Errorf("Anarchy decodes as %q, want criminal", got)
	}
	if g, ok := governmentsByName["Criminal"]; ok {
		t.Errorf("Criminal decodes as %q; criminal maps to Anarchy alone", g)
	}
	for g, name := range governmentNames {
		if g == "anarchy" {
			t.Errorf("anarchy is a government; it is a security level")
		}
		if g == search.GovernmentCriminal {
			continue
		}
		if words := strings.ReplaceAll(strings.ToLower(name), " ", "_"); words != string(g) {
			t.Errorf("%s maps to %q, which is not its words", g, name)
		}
	}
	for _, v := range list {
		if _, ok := governmentsByName[v]; !ok {
			t.Errorf("the recorded list's %q is not mapped", v)
		}
	}
}

// TestStationTypeNames checks the station type mapping: every type of the
// domain has a Spansh name in the recorded type list, each value is its
// name in lower case with _ for a space, and every value of the recorded
// list is mapped but the types of fleet carriers and settlements, which no
// station type maps to.
func TestStationTypeNames(t *testing.T) {
	list := recordedList(t, fieldType)
	namesMapped(t, search.AllStationTypes(), stationTypeNames, list)
	for typ, name := range stationTypeNames {
		if words := strings.ReplaceAll(strings.ToLower(name), " ", "_"); words != string(typ) {
			t.Errorf("%s maps to %q, which is not its name in lower case", typ, name)
		}
	}
	for class, name := range classTypes {
		if typ, ok := stationTypesByName[name]; ok {
			t.Errorf("the %s type %q decodes as the station type %q", class, name, typ)
		}
	}
	for _, v := range list {
		if _, ok := stationTypesByName[v]; !ok && classOf(v) == search.ClassStation {
			t.Errorf("the recorded list's %q is not mapped", v)
		}
	}
}

// TestNewStationFilterBuilders checks that the government, station type,
// record time and prohibited commodity filters are built in the shapes
// verified against the live service, and that a query that leaves them
// empty writes none of them.
func TestNewStationFilterBuilders(t *testing.T) {
	base := search.StationQuery{ReferenceSystem: "Sol"}

	t.Run("government", func(t *testing.T) {
		q := base
		q.Governments = []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony, search.GovernmentCriminal}
		sameJSON(t, build(t, q).filter(t, "government"), `{"value":["Anarchy","Prison Colony"]}`)
	})
	t.Run("station_types", func(t *testing.T) {
		// The types of Spansh's list the query admits, in the list's order.
		q := base
		q.StationTypes = []search.StationType{search.StationTypePlanetaryPort, search.StationTypePlanetaryOutpost}
		b := build(t, q)
		sameJSON(t, b.filter(t, "type"), `{"value":["Planetary Outpost","Planetary Port"]}`)
		b.onlyFilters(t, "type")
	})
	t.Run("station_types_with_carriers", func(t *testing.T) {
		// The switches add their classes to the types given.
		q := base
		q.StationTypes = []search.StationType{search.StationTypeOutpost}
		q.IncludeFleetCarriers = true
		sameJSON(t, build(t, q).filter(t, "type"), `{"value":["Drake-Class Carrier","Outpost"]}`)
		q.IncludeSettlements = true
		sameJSON(t, build(t, q).filter(t, "type"), `{"value":["Drake-Class Carrier","Outpost","Settlement"]}`)
	})
	t.Run("updated_after", func(t *testing.T) {
		q := base
		q.UpdatedAfter = builderNow.AddDate(0, 0, -3)
		sameJSON(t, build(t, q).filter(t, "updated_at"),
			`{"comparison":"<=>","value":["2026-12-01T23:25:00Z","2026-12-04T23:25:00Z"]}`)
		// A start inside a second moves to the next whole one, so the range
		// never reaches outside the window rows are verified against.
		q.UpdatedAfter = builderNow.AddDate(0, 0, -3).Add(250 * time.Millisecond)
		sameJSON(t, build(t, q).filter(t, "updated_at"),
			`{"comparison":"<=>","value":["2026-12-01T23:25:01Z","2026-12-04T23:25:00Z"]}`)
	})
	t.Run("prohibited_commodity", func(t *testing.T) {
		// Written as a caller might; search.Service resolves Spansh's
		// spelling.
		q := base
		q.ProhibitedCommodity = " narcotics"
		sameJSON(t, build(t, q).filter(t, "prohibited_commodities"), `[{"name":{"value":["Narcotics"]}}]`)
	})
	t.Run("no_new_filter_no_new_key", func(t *testing.T) {
		build(t, base).onlyFilters(t, "type")
		sameJSON(t, build(t, base).filter(t, "type"), defaultTypes)
		for _, c := range stationCases {
			b := build(t, c.query)
			for _, key := range []string{"government", "prohibited_commodities", "updated_at"} {
				_, has := b.Filters[key]
				if want := key == "prohibited_commodities" && c.query.ProhibitedCommodity != ""; has != want {
					t.Errorf("%s: the request has a %q filter %t, want %t", c.name, key, has, want)
				}
			}
		}
	})
	t.Run("updated_after_without_window_is_a_bug", func(t *testing.T) {
		// Only search.Service sets the window: a query that did not come
		// from it is the caller's bug, not Spansh's.
		q, err := search.StationQuery{ReferenceSystem: "Sol", UpdatedAfter: builderNow.AddDate(0, 0, -1)}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		_, _, err = seededClient(t).stationSearch(context.Background(), q)
		if err == nil || isContract(err) {
			t.Errorf("error = %v, want the caller's bug", err)
		}
	})
}

// TestStationFiltersJoinEverySearch checks that the eight station filters are
// written the same beside a market part, the stations rare goods come from,
// ships and modules as in a station search with none of them, and that they
// change nothing of what each of those writes for itself.
func TestStationFiltersJoinEverySearch(t *testing.T) {
	eight := map[string]string{
		"services":                  `[{"name":{"value":["Universal Cartographics"]}},{"name":{"value":["Black Market"]}}]`,
		"material_trader":           `{"value":["Raw"]}`,
		"technology_broker":         `{"value":["Human"]}`,
		"controlling_minor_faction": `{"value":["Mother Gaia"]}`,
		"government":                `{"value":["Anarchy","Democracy"]}`,
		"type":                      `{"value":["Coriolis Starport","Outpost"]}`,
		"prohibited_commodities":    `[{"name":{"value":["Narcotics"]}}]`,
		"updated_at":                `{"comparison":"<=>","value":["2026-12-01T23:25:00Z","2026-12-04T23:25:00Z"]}`,
	}
	filtered := func(q search.StationQuery) search.StationQuery {
		q.ReferenceSystem = "Sol"
		q.Services = []search.StationService{search.ServiceUniversalCartographics, search.ServiceBlackMarket}
		q.MaterialTraders = []search.MaterialTrader{search.TraderRaw}
		q.TechBrokers = []search.TechBroker{search.BrokerHuman}
		q.ControllingFaction = "Mother Gaia"
		q.Governments = []search.Government{search.GovernmentCriminal, search.GovernmentDemocracy}
		q.StationTypes = []search.StationType{search.StationTypeOutpost, search.StationTypeCoriolisStarport}
		q.ProhibitedCommodity = "narcotics"
		q.UpdatedAfter = builderNow.AddDate(0, 0, -3)
		return q
	}
	holdsTheEight := func(t *testing.T, b built) {
		t.Helper()
		for name, want := range eight {
			sameJSON(t, b.filter(t, name), want)
		}
	}
	alone := build(t, filtered(search.StationQuery{}))
	holdsTheEight(t, alone)
	alone.onlyFilters(t, slices.Collect(maps.Keys(eight))...)

	class := 5
	for _, c := range []struct {
		name  string
		offer search.StationQuery
		keys  []string // the filters the offer writes for itself
	}{
		{"market", search.StationQuery{Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell}},
			[]string{"market", "market_updated_at"}},
		{"rare_goods", search.StationQuery{HomeRareGoods: true}, []string{"marketplace", "market_updated_at"}},
		{"ships", search.StationQuery{Ships: []string{"Python"}}, []string{"ships", "shipyard_updated_at"}},
		{"modules", search.StationQuery{Modules: []search.ModuleFilter{{Name: "Frame Shift Drive", Class: &class, Rating: search.RatingA}}},
			[]string{"modules", "outfitting_updated_at"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := build(t, filtered(c.offer))
			holdsTheEight(t, b)
			b.onlyFilters(t, append(slices.Collect(maps.Keys(eight)), c.keys...)...)

			offer := c.offer
			offer.ReferenceSystem = "Sol"
			without := build(t, offer)
			without.onlyFilters(t, append([]string{"type"}, c.keys...)...)
			for _, key := range c.keys {
				sameJSON(t, b.filter(t, key), string(without.filter(t, key)))
			}
			sameJSON(t, b.Sort, string(without.Sort))
		})
	}
}

// TestUpdatedAfterRequestMatchesGolden runs the recorded search by
// government, station type and record time through search.Service and the
// adapter, on the clock of its sending. The replay server fails the test
// when the request body differs from its golden file; the recorded answer
// must then decode and pass verification, every row a surface station of a
// criminal government on the body Spansh names.
func TestUpdatedAfterRequestMatchesGolden(t *testing.T) {
	r := newReplayAt(t, criminalSurfaceSinceSentAt)
	page, err := r.svc.Stations(context.Background(), criminalSurfaceSinceQuery())
	if err != nil {
		t.Fatalf("Stations: %v", err)
	}
	if len(page.Stations) != 3 || page.Total != 7 || page.TotalIsCapped {
		t.Fatalf("%d rows of %d (capped %t), want the 3 of 7 recorded", len(page.Stations), page.Total, page.TotalIsCapped)
	}
	for i, s := range page.Stations {
		if s.Government != search.GovernmentCriminal || s.Allegiance != "" || !s.Planetary || s.Body == "" {
			t.Errorf("row %d (%s): government %q, allegiance %q, planetary %t, body %q; want criminal, none, true and a body",
				i, s.Name, s.Government, s.Allegiance, s.Planetary, s.Body)
		}
		if s.StationType != search.StationTypePlanetaryOutpost && s.StationType != search.StationTypePlanetaryPort {
			t.Errorf("row %d (%s): station type %q (%q)", i, s.Name, s.StationType, s.Type)
		}
	}
	if len(page.Unmapped) != 0 {
		t.Errorf("notes %+v; the recorded government list is wholly mapped", page.Unmapped)
	}
	if n := r.srv.RequestsTo(stationSearchPath); n != 1 {
		t.Errorf("%d searches sent, want 1", n)
	}
	for _, f := range []listField{fieldType, fieldGovernment} {
		if n := r.srv.RequestsTo(f.path()); n != 1 {
			t.Errorf("%d requests for the %s list, want 1", n, f)
		}
	}
	if slices.ContainsFunc(stationCases, func(c stationCase) bool { return c.golden == "criminal_surface_since" }) {
		t.Error("criminal_surface_since is in stationCases, whose tests run on recorded_at")
	}
}

// TestMissingNewMappedValueStopsSearch checks that a mapped government or
// station type Spansh's list no longer holds stops the search with a
// *search.SourceValueMissingError naming the string and the domain's value,
// before any search request is sent.
func TestMissingNewMappedValueStopsSearch(t *testing.T) {
	cases := []struct {
		name    string
		field   listField
		missing string
		value   string
	}{
		{"government", fieldGovernment, "Anarchy", string(search.GovernmentCriminal)},
		{"station_type", fieldType, "Planetary Port", string(search.StationTypePlanetaryPort)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplayAt(t, criminalSurfaceSinceSentAt)
			holdLists(t, r, map[listField]func([]string) []string{c.field: dropping(t, c.missing)})

			page, err := r.svc.Stations(context.Background(), criminalSurfaceSinceQuery())
			var missing *search.SourceValueMissingError
			if !errors.As(err, &missing) {
				t.Fatalf("error = %v (%T), want a *search.SourceValueMissingError", err, err)
			}
			if missing.List != c.field.String() || missing.Missing != c.missing || missing.Value != c.value {
				t.Errorf("list, missing, value = %q, %q, %q; want %q, %q, %q",
					missing.List, missing.Missing, missing.Value, c.field.String(), c.missing, c.value)
			}
			if len(page.Stations) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Stations))
			}
			if n := r.srv.RequestsTo(stationSearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestDecodeStationFacts checks that a row's government, allegiance, body and
// station type decode for every row, whatever the selection, each empty when
// Spansh gives none or one the mappings lack.
func TestDecodeStationFacts(t *testing.T) {
	row := func(t *testing.T, keys string) search.Station {
		t.Helper()
		return mustDecodeRow(t, `{"name":"Example Port",`+keys+`}`, selection{})
	}
	t.Run("government", func(t *testing.T) {
		for spansh, want := range map[string]search.Government{
			"Anarchy":           search.GovernmentCriminal,
			"Prison Colony":     search.GovernmentPrisonColony,
			"Private Ownership": search.GovernmentPrivateOwnership,
			"None":              search.GovernmentNone,
		} {
			if got := row(t, `"type":"Outpost","government":"`+spansh+`"`).Government; got != want {
				t.Errorf("%q decodes as %q, want %q", spansh, got, want)
			}
		}
		// Whatever the selection asks for.
		s := mustDecodeRow(t, `{"name":"Example Port","government":"Anarchy","market":[]}`, wholeMarketSelection)
		if s.Government != search.GovernmentCriminal {
			t.Errorf("with the whole market: %q, want criminal", s.Government)
		}
	})
	t.Run("government_unknown", func(t *testing.T) {
		for _, keys := range []string{`"government":"Criminal"`, `"government":"Made Up Government"`, `"government":"anarchy"`, `"type":"Outpost"`} {
			if got := row(t, keys).Government; got != "" {
				t.Errorf("%s decodes as %q, want none", keys, got)
			}
		}
	})
	t.Run("allegiance", func(t *testing.T) {
		for spansh, want := range map[string]search.Allegiance{
			"Federation":  search.AllegianceFederation,
			"Independent": search.AllegianceIndependent,
			"Thargoid":    search.AllegianceThargoid,
		} {
			if got := row(t, `"allegiance":"`+spansh+`"`).Allegiance; got != want {
				t.Errorf("%q decodes as %q, want %q", spansh, got, want)
			}
		}
	})
	t.Run("allegiance_absent", func(t *testing.T) {
		// Spansh leaves it out for nearly every independent station: that is
		// none, never independent.
		if got := row(t, `"government":"Cooperative"`).Allegiance; got != "" {
			t.Errorf("no allegiance decodes as %q, want none", got)
		}
	})
	t.Run("allegiance_unknown", func(t *testing.T) {
		for _, a := range []string{"Frontline Solutions", "Made Up Allegiance"} {
			if got := row(t, `"allegiance":"`+a+`"`).Allegiance; got != "" {
				t.Errorf("%q decodes as %q, want none", a, got)
			}
		}
	})
	t.Run("body", func(t *testing.T) {
		if got := row(t, `"is_planetary":true,"body_name":"Example 3 a"`).Body; got != "Example 3 a" {
			t.Errorf("body %q, want Example 3 a", got)
		}
		if got := row(t, `"is_planetary":false`).Body; got != "" {
			t.Errorf("no body_name decodes as %q, want none", got)
		}
		// From the recorded answer: every row is on the surface, with its body.
		for i, s := range decodeFile(t, "criminal_surface_since.json").Stations {
			if !s.Planetary || s.Body == "" {
				t.Errorf("recorded row %d (%s): planetary %t, body %q", i, s.Name, s.Planetary, s.Body)
			}
		}
	})
	t.Run("station_type", func(t *testing.T) {
		for spansh, want := range map[string]search.StationType{
			"Planetary Port":     search.StationTypePlanetaryPort,
			"Surface Settlement": search.StationTypeSurfaceSettlement,
			"Mega ship":          search.StationTypeMegaShip,
			"Made Up Type":       "",
		} {
			s := row(t, `"type":"`+spansh+`"`)
			if s.StationType != want || s.Type != spansh {
				t.Errorf("%q decodes as %q, type %q; want %q and the name kept", spansh, s.StationType, s.Type, want)
			}
		}
	})
	t.Run("carrier_has_no_type", func(t *testing.T) {
		for class, typ := range classTypes {
			s := row(t, `"type":"`+typ+`"`)
			if s.StationType != "" || s.Class != class {
				t.Errorf("%q decodes as the station type %q, class %q; want none, %q", typ, s.StationType, s.Class, class)
			}
		}
	})
}
