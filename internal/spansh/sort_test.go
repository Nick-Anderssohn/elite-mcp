package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"slices"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// nearestStations is the order of a station search that names none and has no
// market part, as search.Service hands it on.
var nearestStations = search.SortOrder[search.StationSort]{By: search.SortDistance, Direction: search.SortAscending}

// systemOrder is an order of a system search.
func systemOrder(by search.SystemOrder, d search.SortDirection) search.SortOrder[search.SystemOrder] {
	return search.SortOrder[search.SystemOrder]{By: by, Direction: d}
}

// measuredSystemSorts is each order of a system search but distance beside the
// field of Spansh's it was measured to sort by, written out here apart from the
// adapter's own mapping.
var measuredSystemSorts = map[search.SystemOrder]string{
	"allegiance": "allegiance", "body_count": "body_count", "controlling_faction": "controlling_minor_faction",
	"controlling_faction_state": "controlling_minor_faction_state", "controlling_power": "controlling_power",
	"estimated_mapping_value_cr": "estimated_mapping_value", "estimated_scan_value_cr": "estimated_scan_value",
	"government": "government", "landmark_value_cr": "landmark_value", "name": "name",
	"nearest_populated_distance_ly": "nearest_populated_distance", "population": "population",
	"power_control_percent": "power_state_control_progress", "power_reinforcement": "power_state_reinforcement",
	"power_state": "power_state", "power_undermining": "power_state_undermining", "powers": "power",
	"primary_economy": "primary_economy", "region": "region", "secondary_economy": "secondary_economy",
	"security": "security", "updated_at": "updated_at", "x_ly": "x", "y_ly": "y", "z_ly": "z",
}

// sortedSystemCase is one recorded system search by an order other than
// distance. Its golden body and answer are requests/systems/<golden>.json and
// responses/system_search/<golden>.json.
type sortedSystemCase struct {
	golden string // the subtest's name too
	query  search.SystemQuery
}

// sortedFromSol is a search within maxLY of Sol in an order, with a page of 3.
func sortedFromSol(maxLY float64, by search.SystemOrder, d search.SortDirection) search.SystemQuery {
	return search.SystemQuery{ReferenceSystem: "Sol", MaxDistanceLY: maxLY, Limit: 3, Sort: systemOrder(by, d)}
}

// sortedSystemCases are the recorded sorted searches: one by each kind of value,
// a number, a word, a time and a list, and one by a figure a system with people
// in it does not have. Between them their rows hold a value for every order.
var sortedSystemCases = []sortedSystemCase{
	{"sorted_by_power_undermining", sortedFromSol(50, search.SystemOrderPowerUndermining, search.SortDescending)},
	{"sorted_by_name", sortedFromSol(15, search.SystemOrderName, search.SortDescending)},
	{"sorted_by_updated_at", sortedFromSol(50, search.SystemOrderUpdatedAt, search.SortAscending)},
	{"sorted_by_powers", sortedFromSol(20, search.SystemOrderPowers, search.SortDescending)},
	{"sorted_by_nearest_populated_distance", sortedFromSol(20, search.SystemOrderNearestPopulatedDistance, search.SortAscending)},
}

// systemsAnswering is newReplay with the system search q answered with answer,
// JSON of a system search's shape: the request the adapter builds for q, and no
// other body, gets it.
func systemsAnswering(t *testing.T, q search.SystemQuery, answer []byte) replay {
	t.Helper()
	const golden, given = "requests/made.json", "responses/made.json"
	req, _, err := seededClient(t).systemSearch(context.Background(), servicedSystem(t, q))
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	set := overlayFS{os.DirFS(replayDir), fstest.MapFS{golden: {Data: body}, given: {Data: answer}}}
	srv := spanshtest.New(t, set, spanshtest.Options{})
	srv.Handle(spanshtest.Route{Method: "POST", Path: systemSearchPath, Body: golden, Answers: []spanshtest.Answer{{File: given}}})
	client := New(upstream.New(upstream.Options{UserAgent: "elite-mcp-test", Clock: instantClock{}}), srv.URL()+"/")
	return replay{srv: srv, client: client, svc: search.NewService(client, srv.RecordedAt)}
}

// sortValuesOf returns what the adapter gives each row of answer as the value a
// search in the order by was sorted by, before the domain checks the order.
func sortValuesOf(t *testing.T, by search.SystemOrder, d search.SortDirection, answer []byte) ([]search.SortValue, error) {
	t.Helper()
	q := search.SystemQuery{ReferenceSystem: "Sol", Sort: systemOrder(by, d)}
	page, err := systemsAnswering(t, q, answer).client.Systems(context.Background(), servicedSystem(t, q))
	if err != nil {
		if len(page.Systems) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Systems))
		}
		return nil, err
	}
	var out []search.SortValue
	for _, s := range page.Systems {
		out = append(out, s.SortValue)
	}
	return out, nil
}

// TestSystemSortKeys checks the sort of the request for every order.
func TestSystemSortKeys(t *testing.T) {
	recorded := recordedSortableFields(t, sortableSystems)
	if len(measuredSystemSorts) != len(search.AllSystemOrders())-1 {
		t.Errorf("%d fields measured, the domain has %d orders beside distance", len(measuredSystemSorts), len(search.AllSystemOrders())-1)
	}
	for _, by := range search.AllSystemOrders()[1:] {
		t.Run(string(by), func(t *testing.T) {
			field := measuredSystemSorts[by]
			if !slices.Contains(recorded, field) {
				t.Errorf("Spansh's list does not hold %q", field)
			}
			for d, word := range map[search.SortDirection]string{search.SortAscending: "asc", search.SortDescending: "desc"} {
				b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", Sort: systemOrder(by, d)})
				sameJSON(t, b.Sort, `[{"`+field+`":{"direction":"`+word+`"}},{"distance":{"direction":"asc"}}]`)
				b.onlyFilters(t)
			}
		})
	}
	for name, c := range map[string]struct {
		order search.SortOrder[search.SystemOrder]
		want  string
	}{
		"no_order":            {systemOrder("", ""), "asc"},
		"distance_ascending":  {systemOrder("distance", "ascending"), "asc"},
		"distance_descending": {systemOrder("distance", "descending"), "desc"},
	} {
		t.Run(name, func(t *testing.T) {
			q := search.SystemQuery{ReferenceSystem: "Sol", Sort: c.order}
			sameJSON(t, buildSystem(t, q).Sort, `[{"distance":{"direction":"`+c.want+`"}}]`)
			// The replay server refuses any other body.
			r := systemsAnswering(t, q, []byte(`{"count":1,"results":[{"name":"A","distance":1,"population":5}]}`))
			page, err := r.svc.Systems(context.Background(), q)
			if err != nil {
				t.Fatal(err)
			}
			if len(page.Systems) != 1 || !page.Systems[0].SortValue.IsNone() {
				t.Errorf("rows = %+v, want one with no sort value", page.Systems)
			}
			if n := r.srv.RequestsTo(sortableSystems.path); n != 0 {
				t.Errorf("%d requests for the list of sortable fields, want none", n)
			}
		})
	}
}

// TestSystemSortValues checks that each row gives the value of the very key
// Spansh sorted by: every order on recorded rows, against the recorded JSON
// read apart from the adapter, and then what is and is not a value.
func TestSystemSortValues(t *testing.T) {
	for _, by := range search.AllSystemOrders()[1:] {
		t.Run(string(by), func(t *testing.T) {
			// Every row of an answer holds a value for each order it stands
			// for here.
			answer := "sorted_by_power_undermining"
			if by == search.SystemOrderNearestPopulatedDistance {
				answer = "sorted_by_nearest_populated_distance"
			}
			data := readFile(t, "responses/system_search/"+answer+".json")
			var recorded struct {
				Results []map[string]any `json:"results"`
			}
			if err := json.Unmarshal(data, &recorded); err != nil {
				t.Fatal(err)
			}
			got, err := sortValuesOf(t, by, search.SortAscending, data)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 3 || len(recorded.Results) != 3 {
				t.Fatalf("%d values of %d rows, want 3", len(got), len(recorded.Results))
			}
			for i, row := range recorded.Results {
				var want search.SortValue
				switch v := row[measuredSystemSorts[by]].(type) {
				case float64:
					if by == search.SystemOrderPowerControlPercent {
						v *= 100
					}
					want = search.SortNumber(v)
				case string:
					want = search.SortWord(v)
					if by == search.SystemOrderUpdatedAt {
						at, err := time.Parse(time.RFC3339, v)
						if err != nil {
							t.Fatal(err)
						}
						want = search.SortTime(at)
					}
				case []any:
					lowest := v[0].(string)
					for _, e := range v {
						lowest = min(lowest, e.(string))
					}
					want = search.SortWord(lowest)
				}
				if want.IsNone() || got[i] != want {
					t.Errorf("row %d: %s, want %s, and a value", i, got[i], want)
				}
			}
		})
	}

	none := search.SortValue{}
	for _, c := range []struct {
		name string
		by   search.SystemOrder
		row  string
		want search.SortValue
	}{
		{"a_missing_key", "government", `{"name":"A"}`, none},
		{"null", "government", `{"government":null}`, none},
		{"an_empty_word", "government", `{"government":""}`, none},
		{"an_empty_list", "powers", `{"power":[]}`, none},
		{"a_list_of_empty_words", "powers", `{"power":["",""]}`, none},
		{"zero_is_a_value", "power_undermining", `{"power_state_undermining":0}`, search.SortNumber(0)},
		// The domain's row holds 0 for each of the three.
		{"control_progress_of_no_power", "power_control_percent", `{"power_state":"Unoccupied","power":["Yuri Grom"]}`, none},
		{"reinforcement_of_no_power", "power_reinforcement", `{"power_state":"Unoccupied","power":["Yuri Grom"]}`, none},
		{"undermining_of_no_power", "power_undermining", `{"power_state":"Unoccupied","power":["Yuri Grom"]}`, none},
		// Spansh's word, which the domain's row does not hold.
		{"spanshs_own_word", "security", `{"security":"Anarchy"}`, search.SortWord("Anarchy")},
		{"a_word_the_domain_lacks", "security", `{"security":"` + madeUpSecurity + `"}`, search.SortWord(madeUpSecurity)},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := sortValuesOf(t, c.by, search.SortDescending, []byte(`{"count":1,"results":[`+c.row+`]}`))
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0] != c.want {
				t.Errorf("values = %v, want one: %s", got, c.want)
			}
		})
	}
	for d, want := range map[search.SortDirection]string{search.SortAscending: "Aisling Duval", search.SortDescending: "Yuri Grom"} {
		t.Run("the_powers_"+string(d), func(t *testing.T) {
			got, err := sortValuesOf(t, search.SystemOrderPowers, d, []byte(`{"results":[{"power":["Yuri Grom","Aisling Duval","Li Yong-Rui"]}]}`))
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != 1 || got[0] != search.SortWord(want) {
				t.Errorf("values = %v, want %q", got, want)
			}
		})
	}
}

// TestSortKeyOfAnotherType checks that a key Spansh writes as another type
// fails the search sorted by it, naming the row, and, when only sorting needs
// the key, no other search.
func TestSortKeyOfAnotherType(t *testing.T) {
	answer := []byte(`{"count":2,"results":[{"name":"A","body_count":3},{"name":"B","body_count":"many"}]}`)
	t.Run("sorted_by_it", func(t *testing.T) {
		_, err := sortValuesOf(t, search.SystemOrderBodyCount, search.SortAscending, answer)
		ce := asContract(t, err)
		wantDetail(t, ce, "the body_count of row 1")
		if ce.Source != sourceName {
			t.Errorf("source = %q", ce.Source)
		}
	})
	t.Run("sorted_by_another", func(t *testing.T) {
		if _, err := sortValuesOf(t, search.SystemOrderRegion, search.SortAscending, answer); err != nil {
			t.Error(err)
		}
	})
	t.Run("no_order", func(t *testing.T) {
		if _, err := sortValuesOf(t, "", "", answer); err != nil {
			t.Error(err)
		}
	})
	for name, c := range map[string]struct {
		by  search.SystemOrder
		row string
	}{
		"a_number_for_a_word":    {search.SystemOrderRegion, `{"region":7}`},
		"a_word_for_a_number":    {search.SystemOrderLandmarkValue, `{"landmark_value":"7"}`},
		"a_word_for_a_list":      {search.SystemOrderPowers, `{"power":"Yuri Grom"}`},
		"no_time":                {search.SystemOrderUpdatedAt, `{"updated_at":"yesterday"}`},
		"a_word_for_a_fraction":  {search.SystemOrderPowerControlPercent, `{"power_state_control_progress":"0.5"}`},
		"a_list_for_a_word":      {search.SystemOrderSecondaryEconomy, `{"secondary_economy":["None"]}`},
		"yes_or_no_for_a_number": {search.SystemOrderX, `{"x":true}`},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := sortValuesOf(t, c.by, search.SortAscending, []byte(`{"results":[`+c.row+`]}`))
			asContract(t, err)
		})
	}
}

// TestSortableFieldsList checks when Spansh's list of sortable fields is asked
// for, kept and trusted. Every search here is answered with one row that has a
// value for its order.
func TestSortableFieldsList(t *testing.T) {
	ctx := context.Background()
	list := sortableSystems.path
	undermining := sortedFromSol(50, search.SystemOrderPowerUndermining, search.SortDescending)
	population := sortedFromSol(50, search.SystemOrderPopulation, search.SortDescending)
	row := []byte(`{"count":1,"results":[{"name":"A","distance":1,"population":5}]}`)
	wantSent := func(t *testing.T, r replay, lists, searches int) {
		t.Helper()
		if l, s := r.srv.RequestsTo(list), r.srv.RequestsTo(systemSearchPath); l != lists || s != searches {
			t.Errorf("%d requests for the list and %d searches, want %d and %d", l, s, lists, searches)
		}
	}

	t.Run("asked_for_once", func(t *testing.T) {
		r := newReplay(t)
		for _, c := range sortedSystemCases[:2] {
			if _, err := r.svc.Systems(ctx, c.query); err != nil {
				t.Fatal(err)
			}
		}
		wantSent(t, r, 1, 2)
	})
	t.Run("a_failure_is_not_kept", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, list, "", spanshtest.Answer{Status: 503})
		for call := 1; call <= 2; call++ {
			_, err := r.svc.Systems(ctx, undermining)
			if ue := asUnavailable(t, err); !ue.RetryLater {
				t.Errorf("error = %v, want one worth trying later", ue)
			}
			// Each call asks, and asks once more, as for a value list.
			wantSent(t, r, 2*call, 0)
		}
	})
	t.Run("a_field_the_list_lacks", func(t *testing.T) {
		r := systemsAnswering(t, population, row)
		r.answerGet(t, list, "", file(200, "sortable_fields/systems_without_power_state_undermining.json"))

		page, err := r.svc.Systems(ctx, undermining)
		var gone *search.SourceOrderMissingError
		if !errors.As(err, &gone) {
			t.Fatalf("error = %v (%T), want a *search.SourceOrderMissingError", err, err)
		}
		if gone.Order != "power_undermining" || gone.Field != "power_state_undermining" || gone.List != "systems sortable_fields" || gone.Source != sourceName {
			t.Errorf("error = %+v, want the order, its field and the list", *gone)
		}
		wantDetail(t, asContract(t, err), `"power_state_undermining" is not in Spansh's systems sortable_fields list`)
		if len(page.Systems) != 0 {
			t.Errorf("%d rows returned with the error", len(page.Systems))
		}
		wantSent(t, r, 1, 0)

		if page, err := r.svc.Systems(ctx, population); err != nil || len(page.Systems) != 1 {
			t.Errorf("a search by population gives %d rows, %v; want one", len(page.Systems), err)
		}
		wantSent(t, r, 1, 1)
	})
	for name, answer := range map[string]string{
		"an_answer_without_fields_is_not_kept": "errors/invalid_request.json",
		"a_list_of_none_is_not_kept":           "sortable_fields/no_fields.json",
	} {
		t.Run(name, func(t *testing.T) {
			r := systemsAnswering(t, population, row)
			r.answerGet(t, list, "", file(200, answer), file(200, "sortable_fields/systems.json"))
			_, err := r.svc.Systems(ctx, population)
			wantDetail(t, asContract(t, err), "no fields")
			wantSent(t, r, 1, 0)
			for range 2 {
				if _, err := r.svc.Systems(ctx, population); err != nil {
					t.Fatal(err)
				}
			}
			wantSent(t, r, 2, 2)
		})
	}
	t.Run("not_a_list", func(t *testing.T) {
		for _, data := range []string{`[]`, `{"fields":{}}`, `{"fields":["name"]}`, `{"fields":[{"field":7}]}`,
			`{"fields":[{"field":"name"},{"type":"string"}]}`, `{"values":["name"]}`} {
			fields, err := decodeSortableFields([]byte(data))
			if asContract(t, err); fields != nil {
				t.Errorf("%s: fields %q returned with the error", data, fields)
			}
		}
	})
}

// TestAnOrderSpanshDoesNotKeepIsCaught serves an answer whose rows stand nearest
// first, as Spansh gives when it skips a sort key, for a search by population.
func TestAnOrderSpanshDoesNotKeepIsCaught(t *testing.T) {
	q := sortedFromSol(50, search.SystemOrderPopulation, search.SortDescending)
	r := systemsAnswering(t, q, readFile(t, "responses/system_search/boom.json"))
	page, err := r.svc.Systems(context.Background(), q)
	wantDetail(t, asContract(t, err), "rows 0 and 1 are not in descending order of population: 106811 before 193793")
	if len(page.Systems) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Systems))
	}
}

// TestSortedSystemRequestsMatchGolden runs each recorded sorted search through
// search.Service and the adapter. The replay server fails the test when the
// request body differs from its golden file; the recorded answer must then pass
// verification, in its order, with every row and what it was sorted by.
func TestSortedSystemRequestsMatchGolden(t *testing.T) {
	at := func(year int, month time.Month, day, hour, min, sec int) search.SortValue {
		return search.SortTime(time.Date(year, month, day, hour, min, sec, 0, time.UTC))
	}
	want := map[string][]search.SortValue{
		"sorted_by_power_undermining":          {search.SortNumber(170369), search.SortNumber(156859), search.SortNumber(136324)},
		"sorted_by_name":                       {search.SortWord("van Maanen's Star"), search.SortWord("Yin Sector CL-Y d127"), search.SortWord("YZ Ceti")},
		"sorted_by_updated_at":                 {at(2019, 7, 12, 7, 55, 48), at(2019, 7, 12, 7, 55, 48), at(2023, 10, 23, 5, 49, 31)},
		"sorted_by_powers":                     {search.SortWord("Zemina Torval"), search.SortWord("Zemina Torval"), search.SortWord("Zemina Torval")},
		"sorted_by_nearest_populated_distance": {search.SortNumber(1), search.SortNumber(2.59544372410576), search.SortNumber(2.67967611149183)},
	}
	for _, c := range sortedSystemCases {
		t.Run(c.golden, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Systems(context.Background(), c.query)
			if err != nil {
				t.Fatal(err)
			}
			var got []search.SortValue
			for _, s := range page.Systems {
				got = append(got, s.SortValue)
			}
			if !slices.Equal(got, want[c.golden]) {
				t.Errorf("sorted by %v, want %v", got, want[c.golden])
			}
			if page.NoSortValueFound {
				t.Error("the page says that nothing found has a value")
			}
			if n := r.srv.RequestsTo(systemSearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
		})
	}
}
