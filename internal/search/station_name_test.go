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

// The tests of this file cover a station search by name: the name is
// resolved through the source's station-name lookup before the search.

// namedStationPage is a page of one station of Shinrarta Dezhra, at distance
// 0, with the given name.
func namedStationPage(name string) search.StationPage {
	return search.StationPage{
		Stations: []search.Station{{
			MarketID: 128666762, Name: name, Class: search.ClassStation, SystemName: "Shinrarta Dezhra",
			LargestPad: search.PadLarge,
		}},
		Total: 1,
	}
}

// stationNameSource answers a station search in Shinrarta Dezhra with the
// page and its station-name lookup with names.
func stationNameSource(page search.StationPage, names ...string) *fakeSource {
	return &fakeSource{systems: []search.System{shinrata}, page: page, stationNames: names}
}

func TestResolveStationName(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name   string
		given  string
		lookup []string // the lookup's answer
		looked string   // the name the lookup was asked for
		want   []string // the spellings the search asks for; the first is StationName
	}{
		{"exact", "Jameson Memorial", []string{"Jameson Memorial", "Example Memorial"}, "Jameson Memorial",
			[]string{"Jameson Memorial"}},
		// The lookup's first name is not taken on trust.
		{"other_capitals", "  jameson MEMORIAL ", []string{"Example Jameson Base", "Jameson Memorial"}, "jameson MEMORIAL",
			[]string{"Jameson Memorial"}},
		{"repeated_name", "example station", []string{"Example Station", "Example Station", "Example Port"}, "example station",
			[]string{"Example Station"}},
		// Players name stations alike, and the lookup ignores case, so a
		// name may be carried in several spellings: the search is for each
		// of them, in the lookup's order, and for no name it did not offer.
		{"several_spellings_typed_in_none", "example-port",
			[]string{"EXAMPLE PORT", "Example Port Two", "Example Port", "Example Base", "EXAMPLE PORT"}, "example-port",
			[]string{"EXAMPLE PORT", "Example Port"}},
		// A name written exactly as one spelling is still searched in every
		// spelling that matches it, that one first.
		{"several_spellings_typed_as_one", "Example Port",
			[]string{"EXAMPLE PORT", "example port", "Example Port"}, "Example Port",
			[]string{"Example Port", "EXAMPLE PORT", "example port"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := stationNameSource(namedStationPage(tc.want[len(tc.want)-1]), tc.lookup...)
			q := search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: tc.given}
			before := q
			p, err := search.NewService(src, fixedNow).Stations(ctx, q)
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"FindSystems", "FindStationNames", "Stations"}; !slices.Equal(src.calls, want) {
				t.Errorf("calls = %q, want %q: one lookup and one search, whatever the spellings", src.calls, want)
			}
			if !slices.Equal(src.nameLookups, []string{tc.looked}) {
				t.Errorf("lookups = %q, want one, for %q", src.nameLookups, tc.looked)
			}
			sent := src.queries[0]
			if sent.StationName != tc.want[0] {
				t.Errorf("source searched for the station %q, want %q", sent.StationName, tc.want[0])
			}
			if !slices.Equal(sent.StationSpellings, tc.want) || !slices.Equal(sent.SearchedStationNames(), tc.want) {
				t.Errorf("source searched for the spellings %q (%q), want %q",
					sent.StationSpellings, sent.SearchedStationNames(), tc.want)
			}
			// The row is named the last spelling: verification takes any.
			if len(p.Stations) != 1 || p.Stations[0].Name != tc.want[len(tc.want)-1] {
				t.Errorf("rows = %+v, want the one station", p.Stations)
			}
			if !reflect.DeepEqual(q, before) {
				t.Errorf("the caller's query changed to %+v", q)
			}
		})
	}
	for _, tc := range []struct {
		name        string
		given       string
		lookup      []string
		suggestions []string
	}{
		{"unknown", "Jameson Memorail",
			[]string{"Example Base", "Jameson Memorial", "Example Base", "Example Port"},
			[]string{"Example Base", "Jameson Memorial", "Example Port"}},
		{"unknown_keeps_at_most_max_suggestions", "Example",
			[]string{"Example A", "Example A", "Example B", "Example C", "Example B", "Example D", "Example E", "Example F", "Example G"},
			[]string{"Example A", "Example B", "Example C", "Example D", "Example E"}},
		{"no_names", "Zzzqqqx", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := stationNameSource(namedStationPage("Jameson Memorial"), tc.lookup...)
			p, err := search.NewService(src, fixedNow).Stations(ctx,
				search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: tc.given})
			var un *search.UnknownNameError
			if !errors.As(err, &un) {
				t.Fatalf("error = %v, want *UnknownNameError", err)
			}
			if un.Vocabulary != search.VocabStation || un.Name != tc.given || !slices.Equal(un.Suggestions, tc.suggestions) {
				t.Errorf("error = %+v, want vocabulary %s, name %q, suggestions %q", *un, search.VocabStation, tc.given, tc.suggestions)
			}
			if len(un.Suggestions) > search.MaxSuggestions {
				t.Errorf("%d suggestions, more than %d", len(un.Suggestions), search.MaxSuggestions)
			}
			if slices.Contains(src.calls, "Stations") {
				t.Error("the search ran with a name the lookup did not offer")
			}
			if !reflect.DeepEqual(p, search.StationPage{}) {
				t.Errorf("page = %+v, want empty", p)
			}
		})
	}
	t.Run("no_name_no_lookup", func(t *testing.T) {
		for _, given := range []string{"", "  \t"} {
			src := stationNameSource(namedStationPage("Jameson Memorial"), "Jameson Memorial")
			if _, err := search.NewService(src, fixedNow).Stations(ctx,
				search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: given}); err != nil {
				t.Fatal(err)
			}
			if want := []string{"FindSystems", "Stations"}; !slices.Equal(src.calls, want) {
				t.Errorf("name %q: calls = %q, want %q", given, src.calls, want)
			}
			if got := src.queries[0]; got.StationName != "" || got.SearchedStationNames() != nil {
				t.Errorf("name %q: source searched for the station %q (%q), want any",
					given, got.StationName, got.SearchedStationNames())
			}
		}
	})
	t.Run("lookup_fails", func(t *testing.T) {
		cause := &search.SourceUnavailableError{Source: "test", RetryLater: true, Err: errors.New("503")}
		src := stationNameSource(namedStationPage("Jameson Memorial"), "Jameson Memorial")
		src.stationNamesErr = cause
		p, err := search.NewService(src, fixedNow).Stations(ctx,
			search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: "Jameson Memorial"})
		if !errors.Is(err, cause) {
			t.Fatalf("error = %v, want the lookup's error", err)
		}
		if slices.Contains(src.calls, "Stations") {
			t.Error("the search ran after the lookup failed")
		}
		if !reflect.DeepEqual(p, search.StationPage{}) {
			t.Errorf("page = %+v, want empty", p)
		}
	})
}

func TestNormalizeStationName(t *testing.T) {
	for given, want := range map[string]string{
		"  Jameson Memorial\t": "Jameson Memorial",
		"Jameson Memorial":     "Jameson Memorial",
		"   ":                  "",
		"":                     "",
	} {
		q := search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: given}
		got, err := q.Normalize()
		if err != nil {
			t.Errorf("%q: %v", given, err)
			continue
		}
		if got.StationName != want {
			t.Errorf("%q normalises to %q, want %q", given, got.StationName, want)
		}
		if q.StationName != given {
			t.Errorf("Normalize changed the caller's name to %q", q.StationName)
		}
	}
}

func TestVerifyStationsChecksName(t *testing.T) {
	named, err := search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: "Jameson Memorial"}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if err := search.VerifyStations(named, namedStationPage("Jameson Memorial")); err != nil {
		t.Errorf("the station asked for: %v", err)
	}
	for _, other := range []string{"jameson memorial", "Example Port"} {
		wantBreach(t, search.VerifyStations(named, namedStationPage(other)), `is named "`+other+`"`)
	}
	anyName, err := search.StationQuery{ReferenceSystem: "Shinrarta Dezhra"}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	if err := search.VerifyStations(anyName, namedStationPage("Example Port")); err != nil {
		t.Errorf("a query with no name: %v", err)
	}
}

// TestVerifyStationName checks that a row named any of a query's spellings
// passes, and one named none of them, not even in other capitals, is a
// breach.
func TestVerifyStationName(t *testing.T) {
	q, err := search.StationQuery{
		ReferenceSystem:  "Shinrarta Dezhra",
		StationName:      "Example Port",
		StationSpellings: []string{"Example Port", "EXAMPLE PORT"},
	}.Normalize()
	if err != nil {
		t.Fatal(err)
	}
	t.Run("one_of_the_spellings", func(t *testing.T) {
		for _, name := range []string{"Example Port", "EXAMPLE PORT"} {
			if err := search.VerifyStations(q, namedStationPage(name)); err != nil {
				t.Errorf("a row named %q: %v", name, err)
			}
		}
	})
	t.Run("none_of_them", func(t *testing.T) {
		for _, name := range []string{"example port", "Example-Port", "Jameson Memorial"} {
			wantBreach(t, search.VerifyStations(q, namedStationPage(name)),
				`is named "`+name+`", and the station was asked for as one of ["Example Port" "EXAMPLE PORT"]`)
		}
	})
}

// TestStationSpellingsAreTheServicesAlone checks that Service replaces the
// spellings a query brings: with a name, by the lookup's; with none, by
// none, and no lookup is made.
func TestStationSpellingsAreTheServicesAlone(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		name    string
		station string
		want    []string
		calls   []string
	}{
		{"with_a_name", "jameson memorial", []string{"Jameson Memorial"},
			[]string{"FindSystems", "FindStationNames", "Stations"}},
		{"without_a_name", "", nil, []string{"FindSystems", "Stations"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := stationNameSource(namedStationPage("Jameson Memorial"), "Jameson Memorial", "Example Port")
			q := search.StationQuery{
				ReferenceSystem:  "Shinrarta Dezhra",
				StationName:      tc.station,
				StationSpellings: []string{"Example Port", "Jameson Memorial"},
			}
			if _, err := search.NewService(src, fixedNow).Stations(ctx, q); err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(src.calls, tc.calls) {
				t.Errorf("calls = %q, want %q", src.calls, tc.calls)
			}
			sent := src.queries[0]
			if !slices.Equal(sent.StationSpellings, tc.want) || !slices.Equal(sent.SearchedStationNames(), tc.want) {
				t.Errorf("source searched for the spellings %q (%q), want %q: the caller's list is discarded",
					sent.StationSpellings, sent.SearchedStationNames(), tc.want)
			}
			if want := []string{"Example Port", "Jameson Memorial"}; !slices.Equal(q.StationSpellings, want) {
				t.Errorf("the caller's list changed to %q", q.StationSpellings)
			}
		})
	}
}

// TestStationSpellingsOfANormalizedQuery checks the spellings of a query no
// Service prepared: its one name, or any station; and that Normalize keeps
// a list, as a copy.
func TestStationSpellingsOfANormalizedQuery(t *testing.T) {
	normalized := func(name string, spellings []string) search.StationQuery {
		t.Helper()
		n, err := search.StationQuery{ReferenceSystem: "Sol", StationName: name, StationSpellings: spellings}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got := normalized("  Jameson Memorial ", nil).SearchedStationNames(); !slices.Equal(got, []string{"Jameson Memorial"}) {
		t.Errorf("one name: spellings = %q, want the name", got)
	}
	if got := normalized(" ", nil).SearchedStationNames(); got != nil {
		t.Errorf("no name: spellings = %q, want none", got)
	}
	// A list with no name is no name: StationName says whether a station
	// was named.
	if got := normalized("", []string{"Example Port"}).SearchedStationNames(); got != nil {
		t.Errorf("a list and no name: spellings = %q, want none", got)
	}
	list := []string{"Example Port", "EXAMPLE PORT"}
	n := normalized("Example Port", list)
	got := n.SearchedStationNames()
	if !slices.Equal(got, list) {
		t.Errorf("a list: spellings = %q, want %q", got, list)
	}
	n.StationSpellings[0], got[1] = "changed", "changed"
	if !slices.Equal(list, []string{"Example Port", "EXAMPLE PORT"}) {
		t.Errorf("the caller's list changed to %q: Normalize and SearchedStationNames must copy it", list)
	}
}

func TestServiceStationSearchWithAName(t *testing.T) {
	ctx := context.Background()
	query := func(commodity string) search.StationQuery {
		return search.StationQuery{
			ReferenceSystem:     "shinrarta dezhra",
			StationName:         "jameson memorial",
			ReferenceSystemOnly: true,
			Market:              &search.MarketFilter{Commodity: commodity, Side: search.SideBuy},
		}
	}
	source := func() *fakeSource {
		row := marketRow(128666762, 0, search.MarketOffer{Commodity: "Tritium", BuyPrice: 50000, Supply: 100}, time.Hour)
		row.Name, row.SystemName = "Jameson Memorial", "Shinrarta Dezhra"
		src := stationNameSource(search.StationPage{Stations: []search.Station{row}, Total: 1}, "Jameson Memorial")
		src.names = map[search.OpenVocabulary][]string{search.VocabCommodity: commodityNames}
		return src
	}
	t.Run("in_order", func(t *testing.T) {
		src := source()
		p, err := search.NewService(src, fixedNow).Stations(ctx, query("tritium"))
		if err != nil {
			t.Fatal(err)
		}
		if want := []string{"FindSystems", "Names", "FindStationNames", "Stations"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q: the station name after the other names, before the search", src.calls, want)
		}
		got := src.queries[0]
		if got.ReferenceSystem != "Shinrarta Dezhra" || got.StationName != "Jameson Memorial" ||
			!slices.Equal(got.SearchedStationNames(), []string{"Jameson Memorial"}) ||
			got.Market.Commodity != "Tritium" || !got.ReferenceSystemOnly {
			t.Errorf("source query = %+v, want every name in the source's spelling, kept inside the reference system", got)
		}
		if p.Reference != shinrata || len(p.Stations) != 1 || p.Stations[0].Name != "Jameson Memorial" {
			t.Errorf("page = %+v", p)
		}
	})
	t.Run("an_unknown_commodity_stops_before_the_lookup", func(t *testing.T) {
		src := source()
		_, err := search.NewService(src, fixedNow).Stations(ctx, query("Tritum"))
		var un *search.UnknownNameError
		if !errors.As(err, &un) || un.Vocabulary != search.VocabCommodity {
			t.Fatalf("error = %v, want an unknown commodity", err)
		}
		if want := []string{"FindSystems", "Names"}; !slices.Equal(src.calls, want) {
			t.Errorf("calls = %q, want %q", src.calls, want)
		}
	})
}
