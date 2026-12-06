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
		want   string   // the name the search asks for
	}{
		{"exact", "Jameson Memorial", []string{"Jameson Memorial", "Example Memorial"}, "Jameson Memorial", "Jameson Memorial"},
		// The lookup's first name is not taken on trust.
		{"other_capitals", "  jameson MEMORIAL ", []string{"Example Jameson Base", "Jameson Memorial"}, "jameson MEMORIAL", "Jameson Memorial"},
		{"repeated_name", "example station", []string{"Example Station", "Example Station", "Example Port"}, "example station", "Example Station"},
		// Players name stations alike, and the lookup ignores case, so its
		// order between capitals says nothing: a name written exactly is
		// the one searched for, wherever the lookup lists it.
		{"exact_after_other_capitals", "Example Port", []string{"EXAMPLE PORT", "example port", "Example Port"}, "Example Port", "Example Port"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := stationNameSource(namedStationPage(tc.want), tc.lookup...)
			q := search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: tc.given}
			before := q
			p, err := search.NewService(src, fixedNow).Stations(ctx, q)
			if err != nil {
				t.Fatal(err)
			}
			if want := []string{"FindSystems", "FindStationNames", "Stations"}; !slices.Equal(src.calls, want) {
				t.Errorf("calls = %q, want %q", src.calls, want)
			}
			if !slices.Equal(src.nameLookups, []string{tc.looked}) {
				t.Errorf("lookups = %q, want one, for %q", src.nameLookups, tc.looked)
			}
			if got := src.queries[0].StationName; got != tc.want {
				t.Errorf("source searched for the station %q, want %q", got, tc.want)
			}
			if len(p.Stations) != 1 || p.Stations[0].Name != tc.want {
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
			if got := src.queries[0].StationName; got != "" {
				t.Errorf("name %q: source searched for the station %q, want any", given, got)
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
