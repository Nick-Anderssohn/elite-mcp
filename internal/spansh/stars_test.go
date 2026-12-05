package spansh

import (
	"context"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// starCase is one star search of the golden set. The live tests run the same
// queries against the real Spansh. A star search is sent to the body search's
// path, so its golden body and answer are kept with the body search's:
// requests/bodies/<golden>.json and responses/bodies/<golden>.json. Every
// star file is named stars_*.
type starCase struct {
	name   string // the subtest's name
	golden string
	query  search.StarQuery
}

// starCases are the searches of acceptance criterion 7, each with a page of
// 3, apart from the search for any star.
var starCases = []starCase{
	{"NeutronMainStar", "stars_neutron_main", search.StarQuery{
		ReferenceSystem: "Sol", Limit: 3,
		Kinds: []search.StarKind{search.StarNeutron}, MainStarOnly: true,
	}},
	{"WhiteDwarfsWithinDistance", "stars_white_dwarf_achenar", whiteDwarfQuery()},
	{"ScoopableMainStars", "stars_scoopable_main", search.StarQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 15, Limit: 3,
		Kinds: search.ScoopableStarKinds(), MainStarOnly: true,
	}},
	{"ArrivalLimit", "stars_arrival_limit", search.StarQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, MaxArrivalLS: 5000, Limit: 3,
	}},
	{"AnyStar", "stars_any", anyStarQuery()},
}

// whiteDwarfQuery is a search for white dwarfs within 100 ly of Achenar, with
// a page of 3.
func whiteDwarfQuery() search.StarQuery {
	return search.StarQuery{
		ReferenceSystem: "Achenar", MaxDistanceLY: 100, Limit: 3,
		Kinds: []search.StarKind{search.StarWhiteDwarf},
	}
}

// anyStarQuery is a search for stars of any kind within 10 ly of Sol, with a
// page of 10: enough rows to hold stars that are not the main star.
func anyStarQuery() search.StarQuery {
	return search.StarQuery{ReferenceSystem: "Sol", MaxDistanceLY: 10, Limit: 10}
}

// isStarSubtype reports whether s, a value of Spansh's subtype list, names a
// star: every star subtype ends in "Star" or names a black hole, and no
// planet subtype does either.
func isStarSubtype(s string) bool {
	return strings.HasSuffix(s, "Star") || strings.Contains(s, "Black Hole")
}

// buildStar passes q through search.Service, builds the request the
// service's query makes against the recorded value lists, and returns it as
// JSON.
func buildStar(t *testing.T, q search.StarQuery) built {
	t.Helper()
	req, err := seededClient(t).starSearch(context.Background(), servicedStar(t, q))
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

// TestEveryStarSubtypeHasOneKind checks that the kind mapping is a partition
// of Spansh's star subtypes: no subtype is listed under two kinds, so a row's
// subtype names one kind; decoding reads each subtype back to its kind; and
// the mapping holds every star subtype of the recorded list and nothing else.
func TestEveryStarSubtypeHasOneKind(t *testing.T) {
	owner := map[string]search.StarKind{}
	for _, k := range search.AllStarKinds() {
		for _, s := range starSubtypes[k] {
			if other, dup := owner[s]; dup {
				t.Errorf("%q is listed under both %v and %v", s, other, k)
			}
			owner[s] = k
		}
	}
	if len(owner) != 43 {
		t.Errorf("the mapping holds %d subtypes; Spansh's list held 43 star subtypes on 2026-12-05", len(owner))
	}
	if len(starKindsBySubtype) != len(owner) {
		t.Errorf("decoding knows %d subtypes; the mapping holds %d", len(starKindsBySubtype), len(owner))
	}
	for s, k := range owner {
		if got := starKindsBySubtype[s]; got != k {
			t.Errorf("%q decodes as %q, want %q", s, got, k)
		}
	}

	list := recordedList(t, fieldSubtype)
	stars := 0
	for _, s := range list {
		_, mapped := owner[s]
		switch {
		case isStarSubtype(s) && !mapped:
			t.Errorf("the recorded list's star subtype %q has no kind", s)
		case !isStarSubtype(s) && mapped:
			t.Errorf("%q has a kind, but it does not name a star", s)
		}
		if isStarSubtype(s) {
			stars++
		}
	}
	if stars != len(owner) {
		t.Errorf("the recorded list holds %d star subtypes; the mapping holds %d", stars, len(owner))
	}
	// Planet subtypes are not stars, the one that names water included.
	for _, planet := range []string{"Water giant", "Earth-like world", "Class I gas giant"} {
		if !slices.Contains(list, planet) || isStarSubtype(planet) {
			t.Errorf("%q: in the list %t, read as a star %t", planet, slices.Contains(list, planet), isStarSubtype(planet))
		}
	}
}

// TestScoopableKindsHoldOnlyTheirLetter checks that every subtype filed under
// a scoopable kind is a star of that spectral class, and every star of that
// class is filed there: a subtype belongs to a scoopable kind exactly when
// its name starts with the kind's letter in upper case, a space and "(". A
// subtype filed under the wrong kind would make a row claim a star is
// scoopable when it is not, as "MS-type Star" would under m.
func TestScoopableKindsHoldOnlyTheirLetter(t *testing.T) {
	scoopable := search.ScoopableStarKinds()
	if len(scoopable) == 0 {
		t.Fatal("no kind is scoopable; the test proves nothing")
	}
	for _, kinds := range starSubtypes {
		for _, s := range kinds {
			for _, k := range scoopable {
				prefix := strings.ToUpper(string(k)) + " ("
				if filed, named := starKindsBySubtype[s] == k, strings.HasPrefix(s, prefix); filed != named {
					t.Errorf("%q: filed under %v %t, starts with %q %t", s, k, filed, prefix, named)
				}
			}
		}
	}
	for _, s := range []string{"MS-type Star", "S-type Star", "T Tauri Star", "T (Brown dwarf) Star"} {
		if k := starKindsBySubtype[s]; k.Scoopable() {
			t.Errorf("%q is filed under the scoopable kind %v", s, k)
		}
	}
}

// TestStarFilterBuilders checks that each row of the star filter table is
// built in exactly the verified shape, one subtest per row. Each request is
// built from the query search.Service hands to the source.
func TestStarFilterBuilders(t *testing.T) {
	base := search.StarQuery{ReferenceSystem: "Sol"}
	with := func(change func(*search.StarQuery)) search.StarQuery {
		q := base
		change(&q)
		return q
	}

	t.Run("Type", func(t *testing.T) {
		// Every star search asks for stars, even one with no other filter.
		b := buildStar(t, base)
		sameJSON(t, b.filter(t, "type"), `{"value":["Star"]}`)
		b.onlyFilters(t, "type")
	})
	t.Run("Kinds", func(t *testing.T) {
		// One kind is every one of its subtypes, in one group.
		b := buildStar(t, with(func(q *search.StarQuery) { q.Kinds = []search.StarKind{search.StarWhiteDwarf} }))
		sameJSON(t, b.filter(t, "subtype"), `{"value":["White Dwarf (D) Star","White Dwarf (DA) Star",`+
			`"White Dwarf (DAB) Star","White Dwarf (DAV) Star","White Dwarf (DAZ) Star","White Dwarf (DB) Star",`+
			`"White Dwarf (DBV) Star","White Dwarf (DBZ) Star","White Dwarf (DC) Star","White Dwarf (DCV) Star",`+
			`"White Dwarf (DQ) Star"]}`)
		b.onlyFilters(t, "type", "subtype")

		// Several kinds are still one group, holding every subtype of each,
		// kind by kind; a kind given twice is sent once.
		b = buildStar(t, with(func(q *search.StarQuery) {
			q.Kinds = []search.StarKind{search.StarNeutron, search.StarBlackHole, search.StarNeutron, search.StarCarbon}
		}))
		sameJSON(t, b.filter(t, "subtype"), `{"value":["Neutron Star","Black Hole","Supermassive Black Hole",`+
			`"C Star","CJ Star","CN Star","MS-type Star","S-type Star"]}`)
		b.onlyFilters(t, "type", "subtype")

		// Every kind: all 43 subtypes, each once.
		b = buildStar(t, with(func(q *search.StarQuery) { q.Kinds = search.AllStarKinds() }))
		var sent struct {
			Value []string `json:"value"`
		}
		if err := json.Unmarshal(b.filter(t, "subtype"), &sent); err != nil {
			t.Fatal(err)
		}
		if len(sent.Value) != len(starKindsBySubtype) {
			t.Errorf("%d subtypes sent for every kind, want %d", len(sent.Value), len(starKindsBySubtype))
		}
	})
	t.Run("MainStarOnlyTrue", func(t *testing.T) {
		b := buildStar(t, with(func(q *search.StarQuery) { q.MainStarOnly = true }))
		sameJSON(t, b.filter(t, "is_main_star"), `{"value":true}`)
		b.onlyFilters(t, "type", "is_main_star")
	})
	t.Run("MainStarOnlyFalse", func(t *testing.T) {
		// Never sent as false: Spansh writes a star that is not the main star
		// as false in some records and null in others, and a false filter
		// misses the null ones.
		buildStar(t, with(func(q *search.StarQuery) { q.MainStarOnly = false })).onlyFilters(t, "type")
	})
	t.Run("MaxArrivalLS", func(t *testing.T) {
		b := buildStar(t, with(func(q *search.StarQuery) { q.MaxArrivalLS = 1000 }))
		sameJSON(t, b.filter(t, "distance_to_arrival"), `{"comparison":"<=>","value":[0,1000]}`)
		b.onlyFilters(t, "type", "distance_to_arrival")
	})
	t.Run("DistanceSortPagingAndReference", func(t *testing.T) {
		b := buildStar(t, search.StarQuery{ReferenceSystem: "Achenar", MaxDistanceLY: 12.5, Limit: 7, Page: 2})
		sameJSON(t, b.filter(t, "distance"), `{"min":0,"max":12.5}`)
		b.onlyFilters(t, "type", "distance")
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		sameJSON(t, b.Size, `7`)
		sameJSON(t, b.Page, `2`)
		sameJSON(t, b.ReferenceSystem, `"Achenar"`)

		// Always nearest first; Normalize's default page size is written.
		b = buildStar(t, base)
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		sameJSON(t, b.Size, `10`)
		sameJSON(t, b.Page, `0`)
	})
	t.Run("EveryFilterTogether", func(t *testing.T) {
		buildStar(t, search.StarQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 50, MainStarOnly: true, MaxArrivalLS: 10,
			Kinds: []search.StarKind{search.StarM},
		}).onlyFilters(t, "type", "distance", "subtype", "is_main_star", "distance_to_arrival")
	})
}

// TestStarRequestsMatchGolden runs each star search of the golden set through
// search.Service and the adapter. The replay server fails the test when a
// request body differs from its golden file; the recorded answer must then
// decode and pass verification.
func TestStarRequestsMatchGolden(t *testing.T) {
	for _, c := range starCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Stars(context.Background(), c.query)
			if err != nil {
				t.Fatalf("Stars: %v", err)
			}
			if len(page.Stars) == 0 {
				t.Error("no rows; every recorded answer of the golden set has some")
			}
			if page.Reference.Name != c.query.ReferenceSystem || page.Reference.ID == 0 {
				t.Errorf("reference = %+v, want %s", page.Reference, c.query.ReferenceSystem)
			}
			if page.Limit != c.query.Limit || page.Page != 0 {
				t.Errorf("page %d of size %d, want 0 of %d", page.Page, page.Limit, c.query.Limit)
			}
			for _, s := range page.Stars {
				if s.Kind == "" || starKindsBySubtype[s.Subtype] != s.Kind {
					t.Errorf("%s: kind %q for the subtype %q", s.Name, s.Kind, s.Subtype)
				}
			}
			if n := r.srv.RequestsTo(bodySearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			// The type list is read for every star search; the subtype list
			// only when kinds are asked for.
			subtypes := 0
			if len(c.query.Kinds) > 0 {
				subtypes = 1
			}
			if n := r.srv.RequestsTo(fieldBodyType.path()); n != 1 {
				t.Errorf("%d requests for the type list, want 1", n)
			}
			if n := r.srv.RequestsTo(fieldSubtype.path()); n != subtypes {
				t.Errorf("%d requests for the subtype list, want %d", n, subtypes)
			}
			if n := r.srv.RequestsTo(fieldType.path()); n != 0 {
				t.Errorf("%d requests for the station type list, want none", n)
			}
		})
	}
}

// decodeStarFile decodes a recorded star search answer.
func decodeStarFile(t *testing.T, name string) search.StarPage {
	t.Helper()
	page, err := decodeStars(readFile(t, "responses/bodies/"+name))
	if err != nil {
		t.Fatalf("decoding %s: %v", name, err)
	}
	return page
}

// recordedMainStarFlag returns the raw is_main_star value of a row of a
// recorded answer, as written: true, false or null.
func recordedMainStarFlag(t *testing.T, name string, row int) string {
	t.Helper()
	var answer struct {
		Results []map[string]json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(readFile(t, "responses/bodies/"+name), &answer); err != nil {
		t.Fatal(err)
	}
	flag, ok := answer.Results[row]["is_main_star"]
	if !ok {
		t.Fatalf("row %d of %s has no is_main_star key", row, name)
	}
	return string(flag)
}

// TestDecodeStars checks that recorded answers decode into the domain's
// types, one subtest per case, with each subtype's kind as the domain's
// value.
func TestDecodeStars(t *testing.T) {
	t.Run("MainStar", func(t *testing.T) {
		page := decodeStarFile(t, "stars_neutron_main.json")
		if page.Total != countCap || !page.TotalIsCapped || len(page.Stars) != 3 {
			t.Fatalf("total %d, capped %t, %d rows; want %d, capped, 3", page.Total, page.TotalIsCapped, len(page.Stars), countCap)
		}
		if flag := recordedMainStarFlag(t, "stars_neutron_main.json", 0); flag != "true" {
			t.Fatalf("the recorded flag is %s, want true", flag)
		}
		want := search.Star{
			ID:              5532807773,
			Name:            "Jackson's Lighthouse",
			SystemName:      "Jackson's Lighthouse",
			Kind:            search.StarNeutron,
			Subtype:         "Neutron Star",
			SpectralClass:   "N5",
			LuminosityClass: "VII",
			MainStar:        true,
			DistanceLY:      174.005747031528,
			ArrivalLS:       0,
			UpdatedAt:       time.Date(2026, 12, 5, 9, 12, 3, 0, time.UTC),
		}
		if got := page.Stars[0]; !reflect.DeepEqual(got, want) {
			t.Errorf("row 0 =\n %+v\nwant\n %+v", got, want)
		}
	})
	t.Run("MainStarNull", func(t *testing.T) {
		// Alpha Centauri B is not the main star of its system, and Spansh
		// writes its flag as null. A JSON null leaves a bool false.
		if flag := recordedMainStarFlag(t, "stars_any.json", 2); flag != "null" {
			t.Fatalf("the recorded flag is %s, want null", flag)
		}
		want := search.Star{
			ID: 108087569765370219, Name: "Alpha Centauri B", SystemName: "Alpha Centauri",
			Kind: search.StarK, Subtype: "K (Yellow-Orange) Star", SpectralClass: "K1", LuminosityClass: "V",
			MainStar: false, DistanceLY: 4.37712002205788, ArrivalLS: 4589.055585,
			UpdatedAt: time.Date(2026, 12, 5, 9, 0, 36, 0, time.UTC),
		}
		if got := decodeStarFile(t, "stars_any.json").Stars[2]; !reflect.DeepEqual(got, want) {
			t.Errorf("row 2 =\n %+v\nwant\n %+v", got, want)
		}
	})
	t.Run("MainStarFalse", func(t *testing.T) {
		// Mot B is not the main star of its system, and Spansh writes its flag
		// as false.
		if flag := recordedMainStarFlag(t, "stars_subtype_filter_ignored.json", 2); flag != "false" {
			t.Fatalf("the recorded flag is %s, want false", flag)
		}
		row := decodeStarFile(t, "stars_subtype_filter_ignored.json").Stars[2]
		if row.Name != "Mot B" || row.MainStar || row.Kind != search.StarBrownDwarf || row.ArrivalLS != 4.11401 {
			t.Errorf("row 2 = %+v, want Mot B, a brown dwarf that is not the main star", row)
		}
	})
	t.Run("WhiteDwarf", func(t *testing.T) {
		// Every white dwarf is one kind; the subtype keeps its class.
		page := decodeStarFile(t, "stars_white_dwarf_achenar.json")
		if page.Total != 14 || page.TotalIsCapped {
			t.Errorf("total %d, capped %t; want 14, not capped", page.Total, page.TotalIsCapped)
		}
		for i, want := range []struct{ name, subtype, class string }{
			{"NLTT 14641 B", "White Dwarf (DAB) Star", "DAB0"},
			{"LAWD 13 A", "White Dwarf (DA) Star", "DA6"},
			{"LAWD 13 B", "White Dwarf (DC) Star", "DC0"},
		} {
			row := page.Stars[i]
			if row.Name != want.name || row.Kind != search.StarWhiteDwarf || row.Subtype != want.subtype ||
				row.SpectralClass != want.class || row.LuminosityClass != "VII" {
				t.Errorf("row %d = %+v, want %s, a white dwarf of the subtype %q, class %s VII", i, row, want.name, want.subtype, want.class)
			}
		}
	})
	t.Run("UnknownSubtype", func(t *testing.T) {
		// A subtype the mapping lacks decodes with no kind; the rest of the
		// row, and the other rows, are kept.
		page := decodeStarFile(t, "stars_unknown_subtype.json")
		row := page.Stars[2]
		if row.Kind != "" || row.Subtype != "Exotic Star" || row.Name != "Alpha Centauri B" || row.SpectralClass != "K1" {
			t.Errorf("row 2 = %+v, want Alpha Centauri B with no kind and the subtype Exotic Star", row)
		}
		if page.Stars[0].Kind != search.StarG || page.Stars[1].Kind != search.StarG {
			t.Errorf("rows 0 and 1 = %+v, %+v; want G stars", page.Stars[0], page.Stars[1])
		}
	})
	t.Run("IDAbove2To53", func(t *testing.T) {
		// PSR J2144-3933's id is 72057745672512700; a float64 would round it.
		row := decodeStarFile(t, "stars_neutron_main.json").Stars[1]
		const want uint64 = 72057745672512700
		if row.Name != "PSR J2144-3933" || row.ID != want || row.ID <= 1<<53 {
			t.Errorf("row 1 = %q, id %d; want PSR J2144-3933, id %d", row.Name, row.ID, want)
		}
	})
	t.Run("EmptyResult", func(t *testing.T) {
		// Black holes within 10 ly of Sol: none, which is a normal answer.
		r := newReplay(t)
		page, err := r.svc.Stars(context.Background(), search.StarQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 10, Limit: 3,
			Kinds: []search.StarKind{search.StarBlackHole},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Stars) != 0 || page.Stars == nil || page.Total != 0 || page.TotalIsCapped {
			t.Errorf("page = %+v, want an empty list", page)
		}
		if page, err := decodeStars([]byte(`{"count":0}`)); err != nil || page.Stars == nil || len(page.Stars) != 0 {
			t.Errorf("no results key: %+v, %v", page, err)
		}
	})
	t.Run("CappedCount", func(t *testing.T) {
		page, err := decodeStars([]byte(`{"count":10000,"results":[]}`))
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != countCap || !page.TotalIsCapped {
			t.Errorf("total = %d, capped %t; want %d, capped", page.Total, page.TotalIsCapped, countCap)
		}
	})
	t.Run("MissingOrNullKeysAreZero", func(t *testing.T) {
		page, err := decodeStars([]byte(`{"results":[{"name":"A","type":"Star"},
			{"name":"B","type":"Star","subtype":null,"is_main_star":null,"spectral_class":null,"luminosity_class":null,
			"distance_to_arrival":null}]}`))
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range page.Stars {
			if want := (search.Star{Name: row.Name}); !reflect.DeepEqual(row, want) {
				t.Errorf("row = %+v, want %+v", row, want)
			}
		}
	})
	t.Run("RowThatIsNotAStar", func(t *testing.T) {
		// A planet, or a row with no type at all, fails the whole answer.
		for _, data := range []string{
			`{"results":[{"name":"A","type":"Star"},{"name":"B","type":"Planet"}]}`,
			`{"results":[{"name":"A"}]}`,
			`{"results":[{"name":"A","type":"star"}]}`,
		} {
			page, err := decodeStars([]byte(data))
			ce := asContract(t, err)
			wantDetail(t, ce, "the type filter was ignored")
			if len(page.Stars) != 0 {
				t.Errorf("%s: %d rows returned with the error", data, len(page.Stars))
			}
		}
	})
	t.Run("EveryRecordedStarAnswer", func(t *testing.T) {
		n := 0
		for _, s := range seeds(t, replayDir, kindBodies) {
			if strings.HasPrefix(s.name, "responses/bodies/stars_") {
				n++
				if _, err := decodeStars(s.data); err != nil {
					t.Errorf("%s: %v", s.name, err)
				}
			}
		}
		if n < len(starCases) {
			t.Errorf("%d recorded star answers, want at least %d", n, len(starCases))
		}
	})
	t.Run("NotAnAnswer", func(t *testing.T) {
		for _, data := range []string{
			`[]`, `{"count":"many"}`, `{"results":{}}`, `{"results":[{"type":"Star","id64":-1}]}`,
			`{"results":[{"type":"Star","id64":1.5}]}`, `{"results":[{"type":"Star","updated_at":"yesterday"}]}`,
			`{"results":[{"type":"Star","is_main_star":"yes"}]}`, `{"results":[{"type":"Star","is_main_star":1}]}`,
			`{"results":[{"type":"Star","spectral_class":2}]}`, `{"results":[{"type":7}]}`,
		} {
			_, err := decodeStars([]byte(data))
			if ce := asContract(t, err); ce.Source != sourceName {
				t.Errorf("%s: source = %q", data, ce.Source)
			}
		}
	})
}

// TestDecodeBodyTypeList checks that the bodies type list decodes from its
// recorded answer, and that it is read from the bodies path, not from the
// station type list of the same name.
func TestDecodeBodyTypeList(t *testing.T) {
	if got := recordedList(t, fieldBodyType); !slices.Equal(got, []string{"Planet", "Star"}) {
		t.Errorf("the type list = %q, want Planet and Star", got)
	}
	if fieldBodyType.path() != bodyFieldValuesPath+"type" || fieldBodyType.path() == fieldType.path() {
		t.Errorf("the body type list is read from %s", fieldBodyType.path())
	}
	r := newReplay(t)
	for range 2 {
		got, err := r.client.list(context.Background(), fieldBodyType)
		if err != nil {
			t.Fatal(err)
		}
		if !slices.Contains(got, starType) {
			t.Errorf("the served type list %q lacks %q", got, starType)
		}
	}
	if n := r.srv.RequestsTo(fieldBodyType.path()); n != 1 {
		t.Errorf("%d requests for the body type list, want 1", n)
	}
	if n := r.srv.RequestsTo(fieldType.path()); n != 0 {
		t.Errorf("%d requests for the station type list, want none", n)
	}
}

// TestMissingStarMappedValueStopsSearch checks, one subtest per list, that a
// list lacking a string the search would send stops it with a contract error
// before any search request is sent: Star from the type list, which every
// star search sends, and a subtype of the kind asked for from the subtype
// list.
func TestMissingStarMappedValueStopsSearch(t *testing.T) {
	for _, c := range []struct {
		name    string
		field   listField
		edited  string // the recorded list, minus the string
		missing string
		query   search.StarQuery
	}{
		{"Type", fieldBodyType, "type_without_star", `"Star" is not in Spansh's type list`, anyStarQuery()},
		{"Subtype", fieldSubtype, "subtype_without_neutron_star", `"Neutron Star" is not in Spansh's subtype list`, starCases[0].query},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, c.field.path(), "", file(200, "body_field_values/"+c.edited+".json"))

			page, err := r.svc.Stars(context.Background(), c.query)
			ce := asContract(t, err)
			if ce.Source != sourceName {
				t.Errorf("source = %q, want %q", ce.Source, sourceName)
			}
			wantDetail(t, ce, c.missing)
			if len(page.Stars) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Stars))
			}
			if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestIgnoredStarFilterIsCaught serves, for the white dwarf search, the
// answer Spansh gave when the subtype filter was sent under a key it does
// not know: it ignored the filter and returned Achenar and the stars of Mot,
// none a white dwarf. Through the real decoder and search.Service that must
// be a contract error with no rows.
func TestIgnoredStarFilterIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerBodySearch(t, "stars_white_dwarf_achenar", file(200, "bodies/stars_subtype_filter_ignored.json"))

	page, err := r.svc.Stars(context.Background(), whiteDwarfQuery())
	ce := asContract(t, err)
	wantDetail(t, ce, `kind "b" (subtype "B (Blue-White) Star") is not one of [white_dwarf]`)
	if len(page.Stars) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stars))
	}
}

// TestPlanetInStarAnswerIsCaught serves, for the search for any star, the
// answer Spansh gave when the type filter was sent under a key it does not
// know: it ignored the filter and returned Sol and two of its planets. The
// domain's Star has no type for verification to check, so the adapter's
// decoder must catch it: a contract error with no rows.
func TestPlanetInStarAnswerIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerBodySearch(t, "stars_any", file(200, "bodies/planets_in_star_answer.json"))

	page, err := r.svc.Stars(context.Background(), anyStarQuery())
	ce := asContract(t, err)
	if ce.Source != sourceName {
		t.Errorf("source = %q, want %q", ce.Source, sourceName)
	}
	wantDetail(t, ce, `row 1 (body 36028807496337771, "Mercury") of the star search answer has the type "Planet", not "Star"`)
	if len(page.Stars) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Stars))
	}
}

// TestStarSearchRejectsUnnormalisedQuery checks that a kind outside the
// mapping is reported rather than written: Stars takes the service's queries
// only, so this is a caller's bug, not a contract error. A kind mapped to no
// subtype is the same bug.
func TestStarSearchRejectsUnnormalisedQuery(t *testing.T) {
	c := seededClient(t)
	ctx := context.Background()
	q := servicedStar(t, search.StarQuery{ReferenceSystem: "Sol", Kinds: []search.StarKind{search.StarO}})
	if _, err := c.starSearch(ctx, q); err != nil {
		t.Fatalf("the service's own query: %v", err)
	}
	q.Kinds = []search.StarKind{search.StarO, "pulsar"}
	if _, err := c.starSearch(ctx, q); err == nil {
		t.Error("an unmapped kind: no error")
	} else if _, ok := err.(*search.SourceContractError); ok {
		t.Errorf("error = %v; an unmapped kind is the caller's bug, not Spansh's", err)
	}

	_, err := mappedMany(ctx, c, fieldSubtype, []search.StarKind{search.StarO}, map[search.StarKind][]string{search.StarO: nil})
	if err == nil {
		t.Error("a kind with no subtypes: no error")
	} else if _, ok := err.(*search.SourceContractError); ok {
		t.Errorf("error = %v; a kind with no subtypes is the caller's bug, not Spansh's", err)
	}
}

// TestStarSearchErrors checks how a failed star search is reported: a 400 is
// a contract error and is not retried, and a value list that cannot be
// fetched stops the search before it is sent.
func TestStarSearchErrors(t *testing.T) {
	t.Run("400IsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerBodySearch(t, "stars_white_dwarf_achenar", file(400, "errors/invalid_request.json"))

		_, err := r.svc.Stars(context.Background(), whiteDwarfQuery())
		wantDetail(t, asContract(t, err), "star search")
		if n := r.srv.RequestsTo(bodySearchPath); n != 1 {
			t.Errorf("%d searches sent, want 1: a 4xx is not retried", n)
		}
	})
	for _, field := range []listField{fieldBodyType, fieldSubtype} {
		t.Run(field.name+"ListRefusedIsContractError", func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, field.path(), "", spanshtest.Answer{Status: 404})

			_, err := r.svc.Stars(context.Background(), whiteDwarfQuery())
			wantDetail(t, asContract(t, err), field.name+" value list")
			if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}
