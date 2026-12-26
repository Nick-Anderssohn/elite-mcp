package search_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// prohibitedNames is Spansh's list of prohibited goods as measured on
// 2026-12-12: 19 public names of commodities.
var prohibitedNames = []string{
	"Slaves", "Narcotics", "Imperial Slaves", "Combat Stabilisers", "Battle Weapons",
	"Tobacco", "Landmines", "Personal Weapons", "Bootleg Liquor", "Onionhead Gamma Strain",
	"Nerve Agents", "Liquor", "Beer", "Wine", "Apa Vietii", "Consumer Technology",
	"Performance Enhancers", "Progenitor Cells", "Nanomedicines",
}

// filterSource answers a station search with page, and the lists of the
// prohibited goods and of the ships.
func filterSource(page search.StationPage) *fakeSource {
	return &fakeSource{
		systems: []search.System{sol},
		page:    page,
		names: map[search.OpenVocabulary][]string{
			search.VocabProhibitedCommodity: prohibitedNames,
			search.VocabShip:                {"Python", "Anaconda"},
		},
	}
}

// stationServiced returns q as a Service on the clock now hands it to the
// source.
func stationServiced(t *testing.T, q search.StationQuery, now func() time.Time) search.StationQuery {
	t.Helper()
	src := filterSource(search.StationPage{})
	if _, err := search.NewService(src, now).Stations(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	if len(src.queries) != 1 {
		t.Fatalf("source queried %d times, want once", len(src.queries))
	}
	return src.queries[0]
}

func TestAllGovernments(t *testing.T) {
	closedSet(t, search.AllGovernments, []string{
		"communism", "confederacy", "cooperative", "corporate", "criminal", "democracy",
		"dictatorship", "engineer", "feudal", "megaconstruction", "none", "patronage",
		"prison", "prison_colony", "private_ownership", "theocracy",
	})
	if slices.Contains(search.AllGovernments(), "anarchy") {
		t.Error("anarchy is a government: it is a security level, and the government is criminal")
	}
}

func TestAllStationTypes(t *testing.T) {
	closedSet(t, search.AllStationTypes, []string{
		"asteroid_base", "coriolis_starport", "dockable_planet_station", "dodec_starport",
		"mega_ship", "ocellus_starport", "orbis_starport", "outpost",
		"planetary_construction_depot", "planetary_outpost", "planetary_port",
		"space_construction_depot", "surface_settlement",
	})
}

func TestStationQueryNewFilters(t *testing.T) {
	normalized := func(t *testing.T, q search.StationQuery) search.StationQuery {
		t.Helper()
		q.ReferenceSystem = "Sol"
		n, err := q.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	refused := func(t *testing.T, q search.StationQuery, field, value string) {
		t.Helper()
		q.ReferenceSystem = "Sol"
		_, err := q.Normalize()
		var iq *search.InvalidQueryError
		if !errors.As(err, &iq) {
			t.Fatalf("Normalize = %v, want *InvalidQueryError", err)
		}
		want := search.InvalidQueryError{Field: field, Problem: search.ProblemNotInSet, Value: value}
		if *iq != want {
			t.Errorf("error = %+v, want %+v", *iq, want)
		}
	}

	t.Run("governments_in_set", func(t *testing.T) {
		in := []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony}
		n := normalized(t, search.StationQuery{Governments: in})
		if !slices.Equal(n.Governments, in) {
			t.Errorf("Governments = %v, want %v", n.Governments, in)
		}
		n.Governments[0] = search.GovernmentNone
		if in[0] != search.GovernmentCriminal {
			t.Error("writing into the normalised list changed the caller's")
		}
	})
	t.Run("governments_repeats_dropped", func(t *testing.T) {
		n := normalized(t, search.StationQuery{Governments: []search.Government{
			search.GovernmentDemocracy, search.GovernmentCriminal, search.GovernmentDemocracy,
		}})
		want := []search.Government{search.GovernmentDemocracy, search.GovernmentCriminal}
		if !slices.Equal(n.Governments, want) {
			t.Errorf("Governments = %v, want %v", n.Governments, want)
		}
	})
	t.Run("government_outside_set", func(t *testing.T) {
		refused(t, search.StationQuery{Governments: []search.Government{search.GovernmentCriminal, "anarchy"}}, "Governments", "anarchy")
		refused(t, search.StationQuery{Governments: []search.Government{"Anarchy"}}, "Governments", "Anarchy")
		refused(t, search.StationQuery{Governments: []search.Government{""}}, "Governments", "")
	})
	t.Run("station_types_in_set", func(t *testing.T) {
		n := normalized(t, search.StationQuery{StationTypes: []search.StationType{
			search.StationTypePlanetaryPort, search.StationTypePlanetaryOutpost, search.StationTypePlanetaryPort,
		}})
		want := []search.StationType{search.StationTypePlanetaryPort, search.StationTypePlanetaryOutpost}
		if !slices.Equal(n.StationTypes, want) {
			t.Errorf("StationTypes = %v, want %v", n.StationTypes, want)
		}
	})
	t.Run("station_type_outside_set", func(t *testing.T) {
		refused(t, search.StationQuery{StationTypes: []search.StationType{"drake_class_carrier"}}, "StationTypes", "drake_class_carrier")
		refused(t, search.StationQuery{StationTypes: []search.StationType{search.StationTypeOutpost, "settlement"}}, "StationTypes", "settlement")
		refused(t, search.StationQuery{StationTypes: []search.StationType{"Planetary Port"}}, "StationTypes", "Planetary Port")
	})
	t.Run("prohibited_commodity_trimmed", func(t *testing.T) {
		n := normalized(t, search.StationQuery{ProhibitedCommodity: "  Narcotics \t"})
		if n.ProhibitedCommodity != "Narcotics" {
			t.Errorf("ProhibitedCommodity = %q, want %q", n.ProhibitedCommodity, "Narcotics")
		}
		if !n.ReadsProhibitedCommodities() || n.WholeMarket() {
			t.Errorf("a query with a prohibited commodity: reads the prohibited goods %t, the whole market %t; want true, false",
				n.ReadsProhibitedCommodities(), n.WholeMarket())
		}
	})
	t.Run("blank_prohibited_commodity_is_none", func(t *testing.T) {
		for _, blank := range []string{"", "   "} {
			n := normalized(t, search.StationQuery{ProhibitedCommodity: blank})
			if n.ProhibitedCommodity != "" || n.ReadsProhibitedCommodities() {
				t.Errorf("ProhibitedCommodity %q: normalised to %q, reads the prohibited goods %t; want none",
					blank, n.ProhibitedCommodity, n.ReadsProhibitedCommodities())
			}
		}
	})
	t.Run("updated_after_kept", func(t *testing.T) {
		after := time.Date(2026, 12, 9, 7, 0, 0, 0, time.FixedZone("example", 2*3600))
		n := normalized(t, search.StationQuery{UpdatedAfter: after})
		if !n.UpdatedAfter.Equal(after) || n.UpdatedAfter.Location() != after.Location() {
			t.Errorf("UpdatedAfter = %v, want %v as given", n.UpdatedAfter, after)
		}
		if _, ok := n.UpdatedWindow(); ok {
			t.Error("Normalize set the window of UpdatedAfter; only Service may")
		}
	})
}

func TestStationTypeRule(t *testing.T) {
	all := append(search.AllStationTypes(), "")
	t.Run("no_types_any_station", func(t *testing.T) {
		var q search.StationQuery
		for _, typ := range all {
			if !q.IncludesStation(search.ClassStation, typ) {
				t.Errorf("a station of the type %q is left out with no types asked", typ)
			}
		}
		if q.IncludesStation(search.ClassFleetCarrier, "") || q.IncludesStation(search.ClassSettlement, "") {
			t.Error("a fleet carrier or a settlement is included with neither switch")
		}
		// With no types asked, the rule is the class rule.
		for _, c := range search.AllStationClasses() {
			if got, want := q.IncludesStation(c, ""), q.IncludesClass(c); got != want {
				t.Errorf("class %s: IncludesStation = %t, IncludesClass = %t", c, got, want)
			}
		}
	})
	t.Run("types_narrow_stations", func(t *testing.T) {
		asked := []search.StationType{search.StationTypePlanetaryPort, search.StationTypePlanetaryOutpost}
		q := search.StationQuery{StationTypes: asked}
		for _, typ := range search.AllStationTypes() {
			if got, want := q.IncludesStation(search.ClassStation, typ), slices.Contains(asked, typ); got != want {
				t.Errorf("type %s with %v asked: included %t, want %t", typ, asked, got, want)
			}
		}
	})
	t.Run("unknown_type_only_without_types", func(t *testing.T) {
		if !(search.StationQuery{}).IncludesStation(search.ClassStation, "") {
			t.Error("a station of a type the domain does not know is left out with no types asked")
		}
		q := search.StationQuery{StationTypes: []search.StationType{search.StationTypeOutpost}}
		if q.IncludesStation(search.ClassStation, "") {
			t.Error("a station of a type the domain does not know is included when types are asked")
		}
	})
	t.Run("carriers_by_their_switch", func(t *testing.T) {
		for _, types := range [][]search.StationType{nil, {search.StationTypePlanetaryPort}} {
			with := search.StationQuery{StationTypes: types, IncludeFleetCarriers: true}
			without := search.StationQuery{StationTypes: types, IncludeSettlements: true}
			if !with.IncludesStation(search.ClassFleetCarrier, "") {
				t.Errorf("types %v: a fleet carrier is left out with its switch", types)
			}
			if without.IncludesStation(search.ClassFleetCarrier, "") {
				t.Errorf("types %v: a fleet carrier is included without its switch", types)
			}
			if with.IncludesStation(search.ClassSettlement, "") {
				t.Errorf("types %v: the carriers' switch includes a settlement", types)
			}
		}
	})
	t.Run("settlements_by_their_switch", func(t *testing.T) {
		for _, types := range [][]search.StationType{nil, {search.StationTypeOutpost}} {
			with := search.StationQuery{StationTypes: types, IncludeSettlements: true}
			without := search.StationQuery{StationTypes: types, IncludeFleetCarriers: true}
			if !with.IncludesStation(search.ClassSettlement, "") {
				t.Errorf("types %v: a settlement is left out with its switch", types)
			}
			if without.IncludesStation(search.ClassSettlement, "") {
				t.Errorf("types %v: a settlement is included without its switch", types)
			}
			if with.IncludesStation(search.ClassFleetCarrier, "") {
				t.Errorf("types %v: the settlements' switch includes a fleet carrier", types)
			}
		}
	})
}

func TestUpdatedAfterWindow(t *testing.T) {
	ctx := context.Background()
	zone := time.FixedZone("example", -8*3600)
	after := time.Date(2026, 12, 1, 0, 0, 0, 0, zone)

	t.Run("window_from_the_clock", func(t *testing.T) {
		sent := stationServiced(t, search.StationQuery{ReferenceSystem: "Sol", UpdatedAfter: after}, fixedNow)
		w, ok := sent.UpdatedWindow()
		if !ok {
			t.Fatal("the query sent has no window of UpdatedAfter")
		}
		want := search.TimeWindow{From: after.UTC(), To: fixedNow().UTC()}
		if w != want {
			t.Errorf("window = %v, want %v", w, want)
		}
		if w.From.Location() != time.UTC || w.To.Location() != time.UTC {
			t.Errorf("window in %v to %v, want both ends in UTC", w.From.Location(), w.To.Location())
		}
		if _, ok := sent.MarketWindow(); ok {
			t.Error("the window of UpdatedAfter gave the query a market window")
		}
	})
	t.Run("no_window_without_updated_after", func(t *testing.T) {
		sent := stationServiced(t, search.StationQuery{ReferenceSystem: "Sol"}, fixedNow)
		if w, ok := sent.UpdatedWindow(); ok {
			t.Errorf("a query with no UpdatedAfter has the window %v", w)
		}
	})
	t.Run("a_brought_window_is_replaced", func(t *testing.T) {
		earlier := func() time.Time { return fixedNow().Add(-48 * time.Hour) }
		kept := stationServiced(t, search.StationQuery{ReferenceSystem: "Sol", UpdatedAfter: after}, earlier)
		sent := stationServiced(t, kept, fixedNow)
		w, _ := sent.UpdatedWindow()
		if !w.To.Equal(fixedNow()) {
			t.Errorf("window ends at %v, want the clock's now %v, not the window brought", w.To, fixedNow())
		}
		// Nor does a query keep its window once its UpdatedAfter is cleared.
		kept.UpdatedAfter = time.Time{}
		if w, ok := stationServiced(t, kept, fixedNow).UpdatedWindow(); ok {
			t.Errorf("a query whose UpdatedAfter was cleared has the window %v", w)
		}
	})
	t.Run("later_than_now_asks_nothing", func(t *testing.T) {
		for _, later := range []time.Time{fixedNow().Add(time.Second), fixedNow().Add(24 * time.Hour)} {
			src := filterSource(goodPage())
			q := search.StationQuery{ReferenceSystem: "sol", UpdatedAfter: later, Page: 1, Limit: 5}
			p, err := search.NewService(src, fixedNow).Stations(ctx, q)
			if err != nil {
				t.Fatal(err)
			}
			want := search.StationPage{Reference: sol, Page: 1, Limit: 5}
			if !reflect.DeepEqual(p, want) {
				t.Errorf("UpdatedAfter %v: page = %+v, want %+v", later, p, want)
			}
			if slices.Contains(src.calls, "Stations") {
				t.Errorf("UpdatedAfter %v: the source was asked for a search", later)
			}
		}
	})
	t.Run("no_whole_second_asks_nothing", func(t *testing.T) {
		now := func() time.Time { return time.Date(2026, 12, 4, 21, 0, 0, 700_000_000, time.UTC) }
		src := filterSource(goodPage())
		after := time.Date(2026, 12, 4, 21, 0, 0, 200_000_000, time.UTC)
		p, err := search.NewService(src, now).Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", UpdatedAfter: after})
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Stations) != 0 || p.Total != 0 || p.Reference != sol || p.Limit != search.DefaultLimit {
			t.Errorf("page = %+v, want an empty page of its reference and limit", p)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("a window holding no whole second was searched")
		}
		// A window that holds one whole second, at its start, is searched.
		src = filterSource(search.StationPage{})
		onTheSecond := time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC)
		if _, err := search.NewService(src, now).Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", UpdatedAfter: onTheSecond}); err != nil {
			t.Fatal(err)
		}
		if len(src.queries) != 1 {
			t.Fatalf("a window holding a whole second: %d searches, want 1", len(src.queries))
		}
		if w, _ := src.queries[0].UpdatedWindow(); !w.From.Equal(onTheSecond) || !w.To.Equal(now()) {
			t.Errorf("window = %v, want %v to %v", w, onTheSecond, now())
		}
	})
}

// filteredQuery asks for every new filter, as a Service hands it to the
// source.
func filteredQuery(t *testing.T, carriers bool) search.StationQuery {
	t.Helper()
	return stationServiced(t, search.StationQuery{
		ReferenceSystem:      "Sol",
		Governments:          []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony},
		StationTypes:         []search.StationType{search.StationTypePlanetaryPort, search.StationTypePlanetaryOutpost},
		ProhibitedCommodity:  "narcotics",
		UpdatedAfter:         time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC),
		IncludeFleetCarriers: carriers,
	}, fixedNow)
}

// filteredRow satisfies filteredQuery at the given distance.
func filteredRow(id uint64, distance float64) search.Station {
	return search.Station{
		MarketID: id, Name: "Example Port", Type: "Planetary Port", StationType: search.StationTypePlanetaryPort,
		Class: search.ClassStation, SystemName: "Example System", DistanceLY: distance, Planetary: true,
		LargestPad: search.PadLarge, Government: search.GovernmentCriminal, Body: "Example System A 1",
		ProhibitedCommodities: []string{"Slaves", "Narcotics"},
		UpdatedAt:             time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC),
	}
}

func TestVerifyNewStationFilters(t *testing.T) {
	q := filteredQuery(t, false)
	if q.ProhibitedCommodity != "Narcotics" {
		t.Fatalf("ProhibitedCommodity sent = %q, want the source's spelling", q.ProhibitedCommodity)
	}
	w, ok := q.UpdatedWindow()
	if !ok {
		t.Fatal("the query sent has no window of UpdatedAfter")
	}
	accepts := func(t *testing.T, q search.StationQuery, rows ...search.Station) {
		t.Helper()
		if err := search.VerifyStations(q, search.StationPage{Stations: rows}); err != nil {
			t.Errorf("VerifyStations = %v, want none", err)
		}
	}
	rejects := func(t *testing.T, q search.StationQuery, part string, rows ...search.Station) {
		t.Helper()
		wantBreach(t, search.VerifyStations(q, search.StationPage{Stations: rows}), part)
	}
	with := func(edit func(*search.Station)) search.Station {
		s := filteredRow(2, 5)
		edit(&s)
		return s
	}

	t.Run("government_matches", func(t *testing.T) {
		accepts(t, q, filteredRow(1, 1), with(func(s *search.Station) { s.Government = search.GovernmentPrisonColony }))
	})
	t.Run("government_differs", func(t *testing.T) {
		rejects(t, q, `government "democracy" is not one of [criminal prison_colony]`,
			filteredRow(1, 1), with(func(s *search.Station) { s.Government = search.GovernmentDemocracy }))
	})
	t.Run("government_missing", func(t *testing.T) {
		rejects(t, q, `government "" is not one of`, with(func(s *search.Station) { s.Government = "" }))
		// With no government asked, a row with none is accepted.
		loose := filteredQuery(t, false)
		loose.Governments = nil
		accepts(t, loose, with(func(s *search.Station) { s.Government = "" }))
	})
	t.Run("type_asked", func(t *testing.T) {
		accepts(t, q, filteredRow(1, 1), with(func(s *search.Station) {
			s.Type, s.StationType = "Planetary Outpost", search.StationTypePlanetaryOutpost
		}))
	})
	t.Run("type_not_asked", func(t *testing.T) {
		rejects(t, q, `is of the type "outpost" ("Outpost"), which is not one of [planetary_port planetary_outpost]`,
			with(func(s *search.Station) { s.Type, s.StationType = "Outpost", search.StationTypeOutpost }))
		rejects(t, q, `is of the type "" ("Example New Type")`,
			with(func(s *search.Station) { s.Type, s.StationType = "Example New Type", "" }))
	})
	t.Run("carrier_with_its_switch", func(t *testing.T) {
		carrier := with(func(s *search.Station) {
			s.Type, s.StationType, s.Class, s.Planetary, s.Body = "Drake-Class Carrier", "", search.ClassFleetCarrier, false, ""
		})
		accepts(t, filteredQuery(t, true), filteredRow(1, 1), carrier)
		rejects(t, q, "is a fleet carrier, which the query left out", carrier)
		settlement := with(func(s *search.Station) { s.Type, s.StationType, s.Class = "Settlement", "", search.ClassSettlement })
		rejects(t, filteredQuery(t, true), "is a settlement, which the query left out", settlement)
	})
	t.Run("prohibited_listed", func(t *testing.T) {
		accepts(t, q, filteredRow(1, 1), with(func(s *search.Station) { s.ProhibitedCommodities = []string{"Narcotics"} }))
	})
	t.Run("prohibited_not_listed", func(t *testing.T) {
		rejects(t, q, "does not list Narcotics among the 1 goods it prohibits",
			with(func(s *search.Station) { s.ProhibitedCommodities = []string{"Slaves"} }))
		rejects(t, q, "does not list Narcotics among the 0 goods it prohibits",
			with(func(s *search.Station) { s.ProhibitedCommodities = nil }))
		// Exactly as resolved: another spelling is not the name.
		rejects(t, q, "does not list Narcotics",
			with(func(s *search.Station) { s.ProhibitedCommodities = []string{"narcotics"} }))
	})
	t.Run("updated_inside", func(t *testing.T) {
		accepts(t, q,
			with(func(s *search.Station) { s.DistanceLY, s.UpdatedAt = 1, w.From }),
			with(func(s *search.Station) { s.DistanceLY, s.UpdatedAt = 2, w.To }))
	})
	t.Run("updated_before", func(t *testing.T) {
		rejects(t, q, "record data from 2026-11-30T23:59:59Z is outside the window",
			with(func(s *search.Station) { s.UpdatedAt = w.From.Add(-time.Second) }))
	})
	t.Run("updated_after_now", func(t *testing.T) {
		rejects(t, q, "record data from 2198-",
			with(func(s *search.Station) { s.UpdatedAt = time.Date(2198, 1, 1, 0, 0, 0, 0, time.UTC) }))
		rejects(t, q, "is outside the window",
			with(func(s *search.Station) { s.UpdatedAt = w.To.Add(time.Second) }))
	})
	t.Run("no_window_is_a_bug", func(t *testing.T) {
		raw, err := search.StationQuery{ReferenceSystem: "Sol", UpdatedAfter: w.From}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		err = search.VerifyStations(raw, search.StationPage{})
		var ce *search.SourceContractError
		if err == nil || errors.As(err, &ce) {
			t.Fatalf("VerifyStations of a query with no window of UpdatedAfter = %v, want an error that does not blame the source", err)
		}
	})
	t.Run("a_breach_reaches_no_caller", func(t *testing.T) {
		src := filterSource(search.StationPage{Stations: []search.Station{
			with(func(s *search.Station) { s.Government = search.GovernmentFeudal }),
		}})
		p, err := search.NewService(src, fixedNow).Stations(context.Background(), search.StationQuery{
			ReferenceSystem: "Sol", Governments: []search.Government{search.GovernmentCriminal},
		})
		wantBreach(t, err, "government")
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestProhibitedCommodityName(t *testing.T) {
	ctx := context.Background()
	sent := func(t *testing.T, given string) string {
		t.Helper()
		return stationServiced(t, search.StationQuery{ReferenceSystem: "Sol", ProhibitedCommodity: given}, fixedNow).ProhibitedCommodity
	}
	refusedCall := func(t *testing.T, q search.StationQuery) (*fakeSource, []*search.UnknownNameError) {
		t.Helper()
		src := filterSource(goodPage())
		p, err := search.NewService(src, fixedNow).Stations(ctx, q)
		var un *search.UnknownNamesError
		if !errors.As(err, &un) {
			t.Fatalf("error = %v, want *UnknownNamesError", err)
		}
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("a search was made for an unknown name")
		}
		return src, un.Names
	}

	t.Run("as_typed", func(t *testing.T) {
		for _, name := range []string{"Narcotics", "Onionhead Gamma Strain", "Apa Vietii"} {
			if got := sent(t, name); got != name {
				t.Errorf("%q sent as %q", name, got)
			}
		}
	})
	t.Run("case_spaces_and_punctuation", func(t *testing.T) {
		for given, want := range map[string]string{
			"  narcotics ":           "Narcotics",
			"onionhead-gamma strain": "Onionhead Gamma Strain",
			"IMPERIALSLAVES":         "Imperial Slaves",
		} {
			if got := sent(t, given); got != want {
				t.Errorf("%q sent as %q, want %q", given, got, want)
			}
		}
	})
	t.Run("unknown_is_refused_with_the_list", func(t *testing.T) {
		src, names := refusedCall(t, search.StationQuery{ReferenceSystem: "Sol", ProhibitedCommodity: "Made Up Goods"})
		if len(names) != 1 {
			t.Fatalf("%d names refused, want 1", len(names))
		}
		u := names[0]
		if u.Vocabulary != search.VocabProhibitedCommodity || u.Name != "Made Up Goods" {
			t.Errorf("refused %s %q, want the prohibited commodity as typed", u.Vocabulary, u.Name)
		}
		if !slices.Equal(u.Listed, prohibitedNames) || u.ListSize != len(prohibitedNames) {
			t.Errorf("Listed = %q (size %d), want the whole list of %d", u.Listed, u.ListSize, len(prohibitedNames))
		}
		if !slices.Equal(src.vocabs, []search.OpenVocabulary{search.VocabProhibitedCommodity}) {
			t.Errorf("lists fetched = %q, want the prohibited goods once", src.vocabs)
		}
		// In the call's one refusal, with its other unknown names.
		_, names = refusedCall(t, search.StationQuery{
			ReferenceSystem: "Sol", Ships: []string{"Made Up Ship"}, ProhibitedCommodity: "Made Up Goods",
		})
		var got []string
		for _, n := range names {
			got = append(got, string(n.Vocabulary)+": "+n.Name)
		}
		want := []string{"ship: Made Up Ship", "prohibited commodity: Made Up Goods"}
		if !slices.Equal(got, want) {
			t.Errorf("refused %q, want %q", got, want)
		}
	})
	t.Run("a_final_s_finds_none", func(t *testing.T) {
		for given, closest := range map[string]string{"Narcotic": "Narcotics", "Imperial Slave": "Imperial Slaves"} {
			_, names := refusedCall(t, search.StationQuery{ReferenceSystem: "Sol", ProhibitedCommodity: given})
			if len(names) != 1 || names[0].Name != given {
				t.Fatalf("refused %+v, want %q alone", names, given)
			}
			if len(names[0].Suggestions) == 0 || names[0].Suggestions[0] != closest {
				t.Errorf("%q: suggestions %q, want %q first", given, names[0].Suggestions, closest)
			}
		}
	})
}

// offerSource is filterSource with every open list that a station search with
// an offer resolves a name from, and the name lookup of Mother Gaia.
func offerSource(page search.StationPage) *fakeSource {
	src := shipModuleSource(page)
	src.names[search.VocabProhibitedCommodity] = prohibitedNames
	src.factionNames = map[string][]string{"mother gaia": {"Mother Gaia"}}
	return src
}

// TestStationFiltersWithOffers checks that a query with a market part, with
// the stations rare goods come from, with ships or with modules takes the
// eight station filters as any station query does: together, each reaches the
// source, a row that meets all eight passes, and a row that fails any one of
// them alone is a breach by the source, though its offer answers the query.
func TestStationFiltersWithOffers(t *testing.T) {
	after := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	filters := []struct {
		name  string
		ask   func(*search.StationQuery)
		asked func(search.StationQuery) bool // whether the source received it
		fail  func(*search.Station)
		part  string // part of the breach
	}{
		{"services",
			func(q *search.StationQuery) {
				q.Services = []search.StationService{search.ServiceUniversalCartographics, search.ServiceBlackMarket}
			},
			func(q search.StationQuery) bool {
				return slices.Equal(q.Services, []search.StationService{search.ServiceUniversalCartographics, search.ServiceBlackMarket})
			},
			func(s *search.Station) { s.Services = []search.StationService{search.ServiceUniversalCartographics} },
			"does not offer the service black_market"},
		{"material_trader",
			func(q *search.StationQuery) { q.MaterialTraders = []search.MaterialTrader{search.TraderRaw} },
			func(q search.StationQuery) bool {
				return slices.Equal(q.MaterialTraders, []search.MaterialTrader{search.TraderRaw})
			},
			func(s *search.Station) { s.MaterialTrader = search.TraderEncoded },
			`material trader "encoded" is not one of [raw]`},
		{"technology_broker",
			func(q *search.StationQuery) { q.TechBrokers = []search.TechBroker{search.BrokerHuman} },
			func(q search.StationQuery) bool {
				return slices.Equal(q.TechBrokers, []search.TechBroker{search.BrokerHuman})
			},
			func(s *search.Station) { s.TechBroker = "" },
			`technology broker "" is not one of [human]`},
		{"controlling_faction",
			func(q *search.StationQuery) { q.ControllingFaction = "mother gaia" },
			func(q search.StationQuery) bool { return q.ControllingFaction == "Mother Gaia" },
			func(s *search.Station) { s.ControllingFaction = "Example Union" },
			`is controlled by "Example Union"`},
		{"government",
			func(q *search.StationQuery) { q.Governments = []search.Government{search.GovernmentCriminal} },
			func(q search.StationQuery) bool {
				return slices.Equal(q.Governments, []search.Government{search.GovernmentCriminal})
			},
			func(s *search.Station) { s.Government = search.GovernmentDemocracy },
			`government "democracy" is not one of [criminal]`},
		{"station_types",
			func(q *search.StationQuery) { q.StationTypes = []search.StationType{search.StationTypePlanetaryPort} },
			func(q search.StationQuery) bool {
				return slices.Equal(q.StationTypes, []search.StationType{search.StationTypePlanetaryPort})
			},
			func(s *search.Station) { s.Type, s.StationType = "Outpost", search.StationTypeOutpost },
			`is of the type "outpost"`},
		{"prohibited_commodity",
			func(q *search.StationQuery) { q.ProhibitedCommodity = "narcotics" },
			func(q search.StationQuery) bool { return q.ProhibitedCommodity == "Narcotics" },
			func(s *search.Station) { s.ProhibitedCommodities = []string{"Slaves"} },
			"does not list Narcotics among the 1 goods it prohibits"},
		{"updated_after",
			func(q *search.StationQuery) { q.UpdatedAfter = after },
			func(q search.StationQuery) bool {
				w, ok := q.UpdatedWindow()
				return ok && w.From.Equal(after) && w.To.Equal(fixedNow())
			},
			func(s *search.Station) { s.UpdatedAt = after.Add(-time.Hour) },
			"record data from 2026-11-30T23:00:00Z is outside the window"},
	}
	for _, offer := range []struct {
		name  string
		query search.StationQuery
		row   search.Station // answers query, and none of the eight filters yet
	}{
		{"market", marketQuery("Gold", search.SideSell, 0),
			marketRow(1, 5, search.MarketOffer{Commodity: "Gold", SellPrice: 50000, Demand: 800}, time.Hour)},
		{"rare_goods", rareGoodsQuery(), rareRow(1, 5, time.Hour, homeGood("Indi Bourbon"))},
		{"ships", search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"Python"}}, search.Station{
			MarketID: 1, Name: "Station B", Class: search.ClassStation, DistanceLY: 5, LargestPad: search.PadLarge,
			Ships: []search.ShipOffer{shipOffer("Python", 56978179)}, ShipyardUpdatedAt: fixedNow().Add(-time.Hour),
		}},
		{"modules", search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{module("Fuel Scoop", 6, search.RatingA)}},
			search.Station{
				MarketID: 1, Name: "Station B", Class: search.ClassStation, DistanceLY: 5, LargestPad: search.PadLarge,
				Modules:             []search.ModuleOffer{offer("Fuel Scoop", 6, search.RatingA, 25887249)},
				OutfittingUpdatedAt: fixedNow().Add(-time.Hour),
			}},
	} {
		t.Run(offer.name, func(t *testing.T) {
			q := offer.query
			for _, f := range filters {
				f.ask(&q)
			}
			met := offer.row
			met.Services = []search.StationService{search.ServiceBlackMarket, search.ServiceUniversalCartographics}
			met.MaterialTrader, met.TechBroker = search.TraderRaw, search.BrokerHuman
			met.ControllingFaction, met.Government = "Mother Gaia", search.GovernmentCriminal
			met.Type, met.StationType = "Planetary Port", search.StationTypePlanetaryPort
			met.ProhibitedCommodities = []string{"Slaves", "Narcotics"}
			met.UpdatedAt = after.Add(time.Hour)
			run := func(t *testing.T, row search.Station) (search.StationPage, *fakeSource, error) {
				t.Helper()
				src := offerSource(search.StationPage{Stations: []search.Station{row}, Total: 1})
				p, err := search.NewService(src, fixedNow).Stations(context.Background(), q)
				if len(src.queries) != 1 {
					t.Fatalf("source queried %d times, want once (error %v)", len(src.queries), err)
				}
				return p, src, err
			}

			p, src, err := run(t, met)
			if err != nil {
				t.Fatalf("a row that meets all eight: %v", err)
			}
			if len(p.Stations) != 1 {
				t.Errorf("%d rows, want the one that meets all eight", len(p.Stations))
			}
			for _, f := range filters {
				if !f.asked(src.queries[0]) {
					t.Errorf("%s did not reach the source as asked: %+v", f.name, src.queries[0])
				}
			}
			for _, f := range filters {
				row := met
				f.fail(&row)
				p, _, err := run(t, row)
				var ce *search.SourceContractError
				if !errors.As(err, &ce) || !strings.Contains(ce.Detail, f.part) {
					t.Errorf("a row that fails %s: error = %v, want a breach with %q", f.name, err, f.part)
				}
				if !reflect.DeepEqual(p, search.StationPage{}) {
					t.Errorf("a row that fails %s: page = %+v, want empty", f.name, p)
				}
			}
		})
	}
}
