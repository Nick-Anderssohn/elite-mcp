package searchtools_test

import (
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// This file holds the tests of what an answer of find_commodity_markets and
// find_ships_and_modules says of what its rows were matched on: the government,
// the allegiance, the trader, the broker and the time of record a call filters
// on, and the greatest age of the data the search took.

// matchedOnProps are the five properties of a row, each with the argument it
// depends on and a value of it that the station of matchedStation meets.
var matchedOnProps = []struct {
	prop, arg string
	value     any
}{
	{"government", "government", []string{"criminal"}},
	{"allegiance", "allegiance", []string{"empire"}},
	{"material_trader", "material_trader", []string{"raw"}},
	{"technology_broker", "technology_broker", []string{"guardian"}},
	{"updated_at", "updated_after", "2026-12-09"},
}

// matchedStation gives st what the five properties show.
func matchedStation(st *search.Station) {
	st.Government, st.Allegiance = search.GovernmentCriminal, search.AllegianceEmpire
	st.MaterialTrader, st.TechBroker = search.TraderRaw, search.BrokerGuardian
}

// offerAnswerSearches are the searches of answerSearches whose rows show the
// five only for a call that filters on them.
func offerAnswerSearches() []answerSearch { return answerSearches()[1:] }

// TestMatchedOnRows checks that a row of each of the three shows what the call
// filters on, as a row of find_stations shows it, and nothing else of it.
func TestMatchedOnRows(t *testing.T) {
	// shown are those of the five that the row has.
	shown := func(row map[string]any) map[string]any {
		out := map[string]any{}
		for _, p := range matchedOnProps {
			if v, ok := row[p.prop]; ok {
				out[p.prop] = v
			}
		}
		return out
	}
	for _, s := range offerAnswerSearches() {
		// What find_stations shows of the same station.
		_, row := answerSearches()[0].firstRow(t, nil, func(st *search.Station) {
			*st = s.page().Stations[0]
			matchedStation(st)
		})
		all := shown(row)
		if len(all) != len(matchedOnProps) {
			t.Fatalf("a row of find_stations shows %v, want all five", all)
		}

		t.Run(s.name+"/every_filter", func(t *testing.T) {
			args := map[string]any{}
			for _, p := range matchedOnProps {
				args[p.arg] = p.value
			}
			if _, row := s.firstRow(t, args, matchedStation); !reflect.DeepEqual(shown(row), all) {
				t.Errorf("the row shows %v, want what find_stations shows, %v", shown(row), all)
			}
		})
		t.Run(s.name+"/one_filter", func(t *testing.T) {
			for _, p := range matchedOnProps {
				_, row := s.firstRow(t, map[string]any{p.arg: p.value}, matchedStation)
				if want := map[string]any{p.prop: all[p.prop]}; !reflect.DeepEqual(shown(row), want) {
					t.Errorf("with %s alone the row shows %v, want %v", p.arg, shown(row), want)
				}
			}
		})
		t.Run(s.name+"/a_list_of_every_value", func(t *testing.T) {
			_, row := s.firstRow(t, map[string]any{"material_trader": strs(search.AllMaterialTraders())}, matchedStation)
			if want := map[string]any{"material_trader": "raw"}; !reflect.DeepEqual(shown(row), want) {
				t.Errorf("the row shows %v, want %v", shown(row), want)
			}
		})
		t.Run(s.name+"/no_filter", func(t *testing.T) {
			empty := map[string]any{"updated_after": "  "}
			for _, p := range matchedOnProps[:4] {
				empty[p.arg] = []string{}
			}
			for _, args := range []map[string]any{nil, empty} {
				if _, row := s.firstRow(t, args, matchedStation); len(shown(row)) != 0 {
					t.Errorf("with %v the row shows %v, want none of the five", args, shown(row))
				}
			}
		})
		t.Run(s.name+"/independent", func(t *testing.T) {
			_, row := s.firstRow(t, map[string]any{"allegiance": []string{"independent"}}, func(st *search.Station) {
				matchedStation(st)
				st.Allegiance = ""
			})
			if len(shown(row)) != 0 {
				t.Errorf("the row shows %v, want no allegiance, which Spansh gives no such station", shown(row))
			}
		})
	}
}

// TestMatchedOnTexts checks that the text of each of the five names the
// argument it depends on first and then has the words of the same property of
// find_stations, and that no row shows what the request fixes.
func TestMatchedOnTexts(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	stations := schemaTexts(t, listedToolNamed(t, cs, findStations).OutputSchema)
	for _, tool := range offerSearches {
		t.Run(tool, func(t *testing.T) {
			listed := listedToolNamed(t, cs, tool)
			texts := schemaTexts(t, listed.OutputSchema)
			for _, p := range matchedOnProps {
				own := stations["stations."+p.prop]
				if want := "Given only when the call gives " + p.arg + ". " + own; own == "" || texts["stations."+p.prop] != want {
					t.Errorf("the text of %s is\n%q\nwant\n%q", p.prop, texts["stations."+p.prop], want)
				}
			}
			row := rowProperties(t, listed, "stations")
			for _, prop := range []string{"services", "controlling_faction", "body", "body_name", "prohibited_commodity", "prohibited_commodities"} {
				if _, ok := row[prop]; ok {
					t.Errorf("a row shows %s", prop)
				}
			}
			const want = "The greatest age, in days, of the data the search took, given because the call named none. Absent when the call gave max_age_days."
			if texts["max_age_days"] != want {
				t.Errorf("the text of the answer's max_age_days is %q, want %q", texts["max_age_days"], want)
			}
		})
	}
	t.Run(findStations, func(t *testing.T) {
		if _, ok := viewOf(t, listedToolNamed(t, cs, findStations).OutputSchema).Properties["max_age_days"]; ok {
			t.Error("the answer of find_stations has max_age_days, and its search has no such limit")
		}
	})
}

// TestAnswerSaysTheAgeTaken checks that an answer gives the age limit of the
// page, whatever it is, when the call named none, with rows and without, and
// not when the call named it.
func TestAnswerSaysTheAgeTaken(t *testing.T) {
	const ran = 17 // no default of any search
	for _, s := range offerAnswerSearches() {
		for _, rows := range []string{"with_rows", "empty"} {
			for name, c := range map[string]struct{ given, want any }{
				"left_out": {nil, float64(ran)}, "given": {ran, nil},
			} {
				t.Run(strings.Join([]string{s.name, rows, name}, "/"), func(t *testing.T) {
					p := s.page()
					p.MaxAgeDays = ran
					if rows == "empty" {
						p.Stations, p.Total = nil, 0
					}
					args := map[string]any{"max_age_days": c.given}
					maps.DeleteFunc(args, func(_ string, v any) bool { return v == nil })
					if _, got := s.answer(t, p, args); got["max_age_days"] != c.want {
						t.Errorf("max_age_days = %v, want %v", got["max_age_days"], c.want)
					}
				})
			}
		}
	}
}
