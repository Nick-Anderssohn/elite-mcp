package spansh

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// bodyCase is one body search of the golden set. The live tests run the
// same queries against the real Spansh.
type bodyCase struct {
	name   string // the subtest's name
	golden string // the golden body and answer: requests/bodies/<golden>.json
	query  search.BodyQuery
}

// bodyCases are the searches of acceptance criterion 7, each from Sol with
// a page of 3. Some names are written as a caller might, not as Spansh
// spells them.
var bodyCases = []bodyCase{
	{"PoloniumOnLandableBodies", "polonium_landable", poloniumQuery(1)},
	{"BiologicalSignals", "biological_signals", search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Limit: 3,
		Signals: []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 3}},
	}},
	{"PainiteHotspots", "painite_hotspots", painiteQuery()},
	{"MetalRichRings", "metal_rich_rings", search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		RingTypes: []search.RingType{search.RingMetalRich},
	}},
	{"EarthLikeWorld", "earth_like_world", search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Limit: 3,
		Subtypes: []string{"earth like world"},
	}},
	{"TwoMaterials", "polonium_and_tungsten", search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Landable: landable(true), Limit: 3,
		Materials: []search.MaterialFilter{{Name: " polonium", MinPercent: 1}, {Name: "Tungsten", MinPercent: 1}},
	}},
	{"GravityLimit", "gravity_limit", search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, MaxGravityG: 0.5, Limit: 3,
	}},
	{"ArrivalLimit", "arrival_limit", search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 10, MaxArrivalLS: 10, Limit: 3,
	}},
	// Scenarios B5 and B6, with a page of 3. Other tests take a case by its
	// place, so later cases are added at the end.
	{"IcyRingsInUnoccupiedSystems", "icy_rings_in_unoccupied_systems", icyRingsInUnoccupiedSystemsQuery()},
	{"IcyRingsInAPowersSystems", "icy_rings_in_a_powers_systems", icyRingsInAPowersSystemsQuery()},
	{"GeneraBacteriumOrFungoida", "genera_bacterium_or_fungoida", generaBacteriumOrFungoidaQuery()},
}

// generaBacteriumOrFungoidaQuery is a search for bodies within 50 ly of Sol
// with Bacterium or Fungoida among their genera, with a page of 3. It is the
// one case of the golden set that sends genera.
func generaBacteriumOrFungoidaQuery() search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		Genera: []search.Genus{search.GenusBacterium, search.GenusFungoida},
	}
}

// icyRingsInUnoccupiedSystemsQuery is a search for bodies within 100 ly of
// Sol with an icy ring, in a system in the unoccupied Powerplay state, with a
// page of 3.
func icyRingsInUnoccupiedSystemsQuery() search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Limit: 3,
		RingTypes:         []search.RingType{search.RingIcy},
		SystemPowerStates: []search.PowerState{search.PowerStateUnoccupied},
	}
}

// icyRingsInAPowersSystemsQuery is a search for bodies within 20 ly of Sol
// with an icy ring, in a system Jerome Archer controls, written as a caller
// might, with a page of 3.
func icyRingsInAPowersSystemsQuery() search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		RingTypes:               []search.RingType{search.RingIcy},
		SystemControllingPowers: []string{"jerome archer"},
	}
}

// poloniumQuery is a search for landable bodies within 50 ly of Sol whose
// surface is at least min percent Polonium, with a page of 3.
func poloniumQuery(min float64) search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Landable: landable(true), Limit: 3,
		Materials: []search.MaterialFilter{{Name: "Polonium", MinPercent: min}},
	}
}

// painiteQuery is a search for bodies within 100 ly of Sol with a Painite
// hotspot in a ring, with a page of 3.
func painiteQuery() search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Limit: 3,
		Hotspots: []search.HotspotFilter{{Mineral: "painite"}},
	}
}

// landable returns a pointer to v, for BodyQuery.Landable.
func landable(v bool) *bool { return &v }

// buildBody passes q through search.Service, builds the request the
// service's query makes against the recorded value lists, and returns it as
// JSON.
func buildBody(t *testing.T, q search.BodyQuery) built {
	t.Helper()
	req, _, err := seededClient(t).bodySearch(context.Background(), servicedBody(t, q))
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

// TestBodyFilterBuilders checks that each row of the body filter table is
// built in exactly the shape verified against the live service, one subtest
// per row. Each request is built from the query search.Service hands to the
// source, so the names are Spansh's own spellings.
func TestBodyFilterBuilders(t *testing.T) {
	base := search.BodyQuery{ReferenceSystem: "Sol"}
	with := func(change func(*search.BodyQuery)) search.BodyQuery {
		q := base
		change(&q)
		return q
	}

	t.Run("Landable", func(t *testing.T) {
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) { q.Landable = landable(true) })).filter(t, "is_landable"),
			`{"value":true}`)
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) { q.Landable = landable(false) })).filter(t, "is_landable"),
			`{"value":false}`)
		// Either: no filter.
		buildBody(t, base).onlyFilters(t)
	})
	t.Run("Subtypes", func(t *testing.T) {
		// Any of them: one group, in Spansh's spelling.
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.Subtypes = []string{"earth-like world", "Water World"}
		})).filter(t, "subtype"), `{"value":["Earth-like world","Water world"]}`)
	})
	t.Run("Materials", func(t *testing.T) {
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "polonium", MinPercent: 1}}
		})).filter(t, "materials"), `[{"name":"Polonium","comparison":"<=>","share":[1,100]}]`)

		// Every one must be met: one entry each. A share of 0 asks only that
		// the material is listed.
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.Materials = []search.MaterialFilter{{Name: "Polonium", MinPercent: 1.25}, {Name: "Tungsten"}}
		})).filter(t, "materials"),
			`[{"name":"Polonium","comparison":"<=>","share":[1.25,100]},{"name":"Tungsten","comparison":"<=>","share":[0,100]}]`)
	})
	t.Run("Signals", func(t *testing.T) {
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 3}}
		})).filter(t, "signals"), `[{"name":"Biological","comparison":"<=>","count":[3,1000000]}]`)

		// One entry each; a count not given is 1.
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{Kind: search.SignalBiological, MinCount: 2}, {Kind: search.SignalGeological}}
		})).filter(t, "signals"),
			`[{"name":"Biological","comparison":"<=>","count":[2,1000000]},{"name":"Geological","comparison":"<=>","count":[1,1000000]}]`)
	})
	t.Run("Hotspots", func(t *testing.T) {
		// The filter is ring_signals, in the shape of a signal.
		b := buildBody(t, with(func(q *search.BodyQuery) {
			q.Hotspots = []search.HotspotFilter{{Mineral: "low temperature diamonds", MinCount: 2}, {Mineral: "Painite"}}
		}))
		sameJSON(t, b.filter(t, "ring_signals"),
			`[{"name":"Low Temperature Diamonds","comparison":"<=>","count":[2,1000000]},{"name":"Painite","comparison":"<=>","count":[1,1000000]}]`)
		b.onlyFilters(t, "ring_signals")
	})
	t.Run("RingTypes", func(t *testing.T) {
		// Any of them: one entry holding every type, a bare list.
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.RingTypes = []search.RingType{search.RingMetalRich}
		})).filter(t, "rings"), `[{"type":["Metal Rich"]}]`)
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.RingTypes = []search.RingType{search.RingMetalRich, search.RingMetallic, search.RingIcy}
		})).filter(t, "rings"), `[{"type":["Metal Rich","Metallic","Icy"]}]`)
	})
	t.Run("Genera", func(t *testing.T) {
		// Any of them: one group, under Spansh's own names, in the query's
		// order, and no other filter.
		b := buildBody(t, with(func(q *search.BodyQuery) {
			q.Genera = []search.Genus{search.GenusBacterium, search.GenusFungoida}
		}))
		sameJSON(t, b.filter(t, "genuses"), `{"value":["Bacterial","Fungoids"]}`)
		b.onlyFilters(t, "genuses")
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.Genera = []search.Genus{search.GenusCrystallineShard, search.GenusFrutexa, search.GenusAmphora}
		})).filter(t, "genuses"), `{"value":["Crystalline Shards","Shrubs","Amphora Plants"]}`)
		// A search by biological signals reads genera but sends none.
		buildBody(t, with(func(q *search.BodyQuery) {
			q.Signals = []search.SignalFilter{{Kind: search.SignalBiological}}
		})).onlyFilters(t, "signals")
	})
	t.Run("SystemPowerStates", func(t *testing.T) {
		// Any of them: one group, in Spansh's spelling, and no other filter.
		b := buildBody(t, with(func(q *search.BodyQuery) {
			q.SystemPowerStates = []search.PowerState{search.PowerStateUnoccupied}
		}))
		sameJSON(t, b.filter(t, "system_power_state"), `{"value":["Unoccupied"]}`)
		b.onlyFilters(t, "system_power_state")
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) {
			q.SystemPowerStates = []search.PowerState{search.PowerStateFortified, search.PowerStateStronghold}
		})).filter(t, "system_power_state"), `{"value":["Fortified","Stronghold"]}`)
	})
	t.Run("SystemControllingPowers", func(t *testing.T) {
		// Any of them: one group, in Spansh's spelling, and no other filter.
		b := buildBody(t, with(func(q *search.BodyQuery) {
			q.SystemControllingPowers = []string{"jerome archer", "A Lavigny Duval"}
		}))
		sameJSON(t, b.filter(t, "system_controlling_power"), `{"value":["Jerome Archer","A. Lavigny-Duval"]}`)
		b.onlyFilters(t, "system_controlling_power")
	})
	t.Run("MaxGravityG", func(t *testing.T) {
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) { q.MaxGravityG = 0.5 })).filter(t, "gravity"),
			`{"comparison":"<=>","value":[0,0.5]}`)
	})
	t.Run("MaxArrivalLS", func(t *testing.T) {
		sameJSON(t, buildBody(t, with(func(q *search.BodyQuery) { q.MaxArrivalLS = 1000 })).filter(t, "distance_to_arrival"),
			`{"comparison":"<=>","value":[0,1000]}`)
	})
	t.Run("DistanceSortPagingAndReference", func(t *testing.T) {
		b := buildBody(t, search.BodyQuery{ReferenceSystem: "Shinrarta Dezhra", MaxDistanceLY: 12.5, Limit: 7, Page: 2})
		sameJSON(t, b.filter(t, "distance"), `{"min":0,"max":12.5}`)
		b.onlyFilters(t, "distance")
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		sameJSON(t, b.Size, `7`)
		sameJSON(t, b.Page, `2`)
		sameJSON(t, b.ReferenceSystem, `"Shinrarta Dezhra"`)

		// Always nearest first; Normalize's default page size is written.
		b = buildBody(t, base)
		sameJSON(t, b.Sort, `[{"distance":{"direction":"asc"}}]`)
		sameJSON(t, b.Size, `10`)
		sameJSON(t, b.Page, `0`)
	})
	t.Run("EveryFilterTogether", func(t *testing.T) {
		buildBody(t, search.BodyQuery{
			ReferenceSystem: "Sol", MaxDistanceLY: 50, Landable: landable(true),
			Subtypes:    []string{"Rocky body"},
			Materials:   []search.MaterialFilter{{Name: "Iron"}},
			Signals:     []search.SignalFilter{{Kind: search.SignalGeological}},
			Hotspots:    []search.HotspotFilter{{Mineral: "Platinum"}},
			RingTypes:   []search.RingType{search.RingRocky},
			MaxGravityG: 1, MaxArrivalLS: 5000,
			SystemPowerStates:       []search.PowerState{search.PowerStateExploited},
			SystemControllingPowers: []string{"Yuri Grom"},
			Genera:                  []search.Genus{search.GenusStratum},
		}).onlyFilters(t, "distance", "is_landable", "subtype", "materials", "signals", "ring_signals", "rings",
			"gravity", "distance_to_arrival", "system_power_state", "system_controlling_power", "genuses")
	})
	t.Run("RangeAlwaysCarriesComparison", func(t *testing.T) {
		for _, e := range []namedRange{shareAtLeast("Iron", 0), countAtLeast("Biological", 1), {}} {
			data, err := json.Marshal(e)
			if err != nil {
				t.Fatal(err)
			}
			var got struct {
				Comparison *string `json:"comparison"`
			}
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if got.Comparison == nil || *got.Comparison != "<=>" {
				t.Errorf("%s: comparison is missing or not <=>", data)
			}
		}
	})
	t.Run("EntryKeepsItsOwnTypes", func(t *testing.T) {
		types := []string{"Icy"}
		rings := ringOfAnyType(types...)
		types[0] = "Rocky"
		data, err := json.Marshal(rings)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, data, `[{"type":["Icy"]}]`)
	})
}

// TestBodyRequestsMatchGolden runs each body search of the golden set through
// search.Service and the adapter. The replay server fails the test when a
// request body differs from its golden file; the recorded answer must then
// decode and pass verification.
func TestBodyRequestsMatchGolden(t *testing.T) {
	for _, c := range bodyCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			page, err := r.svc.Bodies(context.Background(), c.query)
			if err != nil {
				t.Fatalf("Bodies: %v", err)
			}
			if len(page.Bodies) == 0 {
				t.Error("no rows; every recorded answer of the golden set has some")
			}
			if page.Reference.Name != "Sol" || page.Reference.ID != 10477373803 {
				t.Errorf("reference = %+v, want Sol", page.Reference)
			}
			if page.Limit != 3 || page.Page != 0 {
				t.Errorf("page %d of size %d, want 0 of 3", page.Page, page.Limit)
			}
			if n := r.srv.RequestsTo(bodySearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			// The service's names and the adapter's checks share one fetch of
			// each list, and a list is fetched only when the query uses it.
			q := c.query
			for _, list := range []struct {
				field listField
				used  bool
			}{
				{fieldMaterials, len(q.Materials) > 0},
				{fieldSignals, len(q.Signals) > 0},
				{fieldRingSignals, len(q.Hotspots) > 0},
				{fieldRings, len(q.RingTypes) > 0},
				{fieldSubtype, len(q.Subtypes) > 0},
				{fieldSystemPowerState, len(q.SystemPowerStates) > 0},
				// The service resolves a Power through the systems search's
				// controlling_power list, and the adapter checks it against
				// the bodies search's own list too.
				{fieldControllingPower, len(q.SystemControllingPowers) > 0},
				{fieldSystemControllingPower, len(q.SystemControllingPowers) > 0},
				{fieldGenuses, len(q.Genera) > 0},
			} {
				want := 0
				if list.used {
					want = 1
				}
				if n := r.srv.RequestsTo(list.field.path()); n != want {
					t.Errorf("%d requests for the %s list, want %d", n, list.field, want)
				}
			}
		})
	}
}

// decodeBodyFile decodes a recorded body search answer.
func decodeBodyFile(t *testing.T, name string) search.BodyPage {
	t.Helper()
	page, err := decodeBodies(readFile(t, "responses/bodies/"+name), false)
	if err != nil {
		t.Fatalf("decoding %s: %v", name, err)
	}
	return page
}

// TestDecodeBodies checks that recorded answers decode into the domain's
// types, one subtest per case, with signal kinds and ring types as the
// domain's values.
func TestDecodeBodies(t *testing.T) {
	t.Run("RowFields", func(t *testing.T) {
		page := decodeBodyFile(t, "polonium_landable.json")
		if page.Total != 4 || page.TotalIsCapped || len(page.Bodies) != 3 {
			t.Fatalf("total %d, capped %t, %d rows; want 4, not capped, 3", page.Total, page.TotalIsCapped, len(page.Bodies))
		}
		want := search.Body{
			ID:         180145163803298155,
			Name:       "Alpha Centauri B 1",
			SystemName: "Alpha Centauri",
			Type:       "Planet",
			TypeValue:  search.BodyTypePlanet,
			Subtype:    "Metal-rich body",
			DistanceLY: 4.37712002205788,
			ArrivalLS:  4575.52333,
			Landable:   true,
			GravityG:   1.47252513510758,
			// Every material, in the row's alphabetical order.
			Materials: []search.MaterialShare{
				{Name: "Chromium", Percent: 15.833184}, {Name: "Iron", Percent: 35.205727},
				{Name: "Manganese", Percent: 14.539605}, {Name: "Nickel", Percent: 26.628136},
				{Name: "Polonium", Percent: 1.018313}, {Name: "Selenium", Percent: 2.487571},
				{Name: "Tin", Percent: 2.354314}, {Name: "Tungsten", Percent: 1.933148},
			},
			// Planetary Mining Location is not a kind the domain knows.
			Signals: []search.SignalCount{
				{Kind: search.SignalGeological, Count: 2}, {Kind: search.SignalHuman, Count: 15},
				{Kind: search.SignalOther, Count: 1},
			},
			UpdatedAt: time.Date(2026, 12, 4, 18, 56, 40, 0, time.UTC),
		}
		if got := page.Bodies[0]; !reflect.DeepEqual(got, want) {
			t.Errorf("row 0 =\n %+v\nwant\n %+v", got, want)
		}
	})
	t.Run("IDAbove2To53", func(t *testing.T) {
		// Mercury's id is 36028807496337771; a float64 would round it.
		row := decodeBodyFile(t, "gravity_limit.json").Bodies[0]
		const want uint64 = 36028807496337771
		if row.Name != "Mercury" || row.ID != want || row.ID <= 1<<53 {
			t.Errorf("row 0 = %q, id %d; want Mercury, id %d", row.Name, row.ID, want)
		}
	})
	t.Run("StarHasNoGravityMaterialsOrRings", func(t *testing.T) {
		// A star has no is_landable, gravity, materials or signals, and its
		// belts are not rings.
		for _, row := range decodeBodyFile(t, "arrival_limit.json").Bodies {
			if row.Type != "Star" || row.Landable || row.GravityG != 0 || row.Materials != nil || row.Signals != nil || row.Rings != nil {
				t.Errorf("%s = %+v; want a star with no gravity, materials, signals or rings", row.Name, row)
			}
		}
		sol := decodeBodyFile(t, "arrival_limit.json").Bodies[0]
		if sol.Name != "Sol" || sol.ID != 10477373803 || sol.Subtype != "G (White-Yellow) Star" || sol.UpdatedAt.IsZero() {
			t.Errorf("row 0 = %+v, want Sol", sol)
		}
	})
	t.Run("RingsAndHotspots", func(t *testing.T) {
		row := decodeBodyFile(t, "painite_hotspots.json").Bodies[0]
		// The hotspots are each ring's signals. Every ring and hotspot is
		// kept; the service trims them.
		want := []search.Ring{
			{Name: "Barnard's Star 5 A Ring", Type: search.RingMetalRich, Hotspots: []search.HotspotCount{
				{Mineral: "Painite", Count: 2}, {Mineral: "Platinum", Count: 1},
			}},
			{Name: "Barnard's Star 5 B Ring", Type: search.RingIcy, Hotspots: []search.HotspotCount{
				{Mineral: "Bromellite", Count: 1}, {Mineral: "Grandidierite", Count: 1},
				{Mineral: "Low Temperature Diamonds", Count: 1}, {Mineral: "Tritium", Count: 1},
			}},
		}
		if !reflect.DeepEqual(row.Rings, want) {
			t.Errorf("%s's rings = %+v, want %+v", row.Name, row.Rings, want)
		}
		// A row spells a multi-word mineral as the ring_signals list does.
		minerals := recordedList(t, fieldRingSignals)
		for _, r := range row.Rings {
			for _, h := range r.Hotspots {
				if !slices.Contains(minerals, h.Mineral) {
					t.Errorf("the hotspot %q is not in the recorded ring_signals list", h.Mineral)
				}
			}
		}
		// A ring with no hotspots.
		if r := decodeBodyFile(t, "metal_rich_rings.json").Bodies[2].Rings[1]; r.Type != search.RingIcy || r.Hotspots != nil {
			t.Errorf("ring = %+v, want an icy ring with no hotspots", r)
		}
	})
	t.Run("NoRings", func(t *testing.T) {
		for _, row := range decodeBodyFile(t, "polonium_landable.json").Bodies {
			if row.Rings != nil {
				t.Errorf("%s's rings = %+v, want none", row.Name, row.Rings)
			}
		}
	})
	t.Run("SignalKindsAreDomainValues", func(t *testing.T) {
		row := decodeBodyFile(t, "biological_signals.json").Bodies[1]
		want := []search.SignalCount{{Kind: search.SignalBiological, Count: 5}, {Kind: search.SignalHuman, Count: 8}}
		if !reflect.DeepEqual(row.Signals, want) {
			t.Errorf("%s's signals = %+v, want %+v", row.Name, row.Signals, want)
		}
	})
	t.Run("UnknownSignalAndRingType", func(t *testing.T) {
		// A signal kind the domain does not know is dropped; a ring of a type
		// it does not know keeps its hotspots and has no type.
		page, err := decodeBodies([]byte(`{"count":1,"results":[{"name":"A",
			"signals":[{"name":"Major Anomaly","count":1},{"name":"biological","count":2},{"name":"Thargoid","count":3}],
			"rings":[{"name":"A Ring","type":"Crystalline","signals":[{"name":"Painite","count":1}]}]}]}`), false)
		if err != nil {
			t.Fatal(err)
		}
		row := page.Bodies[0]
		if want := []search.SignalCount{{Kind: search.SignalThargoid, Count: 3}}; !reflect.DeepEqual(row.Signals, want) {
			t.Errorf("signals = %+v, want %+v", row.Signals, want)
		}
		want := []search.Ring{{Name: "A Ring", Hotspots: []search.HotspotCount{{Mineral: "Painite", Count: 1}}}}
		if !reflect.DeepEqual(row.Rings, want) {
			t.Errorf("rings = %+v, want %+v", row.Rings, want)
		}
	})
	t.Run("MissingOrNullKeysAreZero", func(t *testing.T) {
		page, err := decodeBodies([]byte(`{"results":[{"name":"A"},
			{"name":"B","is_landable":null,"gravity":null,"materials":null,"signals":null,"rings":null}]}`), false)
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range page.Bodies {
			if want := (search.Body{Name: row.Name}); !reflect.DeepEqual(row, want) {
				t.Errorf("row = %+v, want %+v", row, want)
			}
		}
	})
	t.Run("EmptyResult", func(t *testing.T) {
		// Polonium at 1.5% or more near Sol: nothing, which is a normal answer.
		r := newReplay(t)
		page, err := r.svc.Bodies(context.Background(), poloniumQuery(1.5))
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Bodies) != 0 || page.Bodies == nil || page.Total != 0 || page.TotalIsCapped {
			t.Errorf("page = %+v, want an empty list", page)
		}
		if page, err := decodeBodies([]byte(`{"count":0}`), false); err != nil || page.Bodies == nil || len(page.Bodies) != 0 {
			t.Errorf("no results key: %+v, %v", page, err)
		}
	})
	t.Run("CappedCount", func(t *testing.T) {
		page, err := decodeBodies([]byte(`{"count":10000,"results":[]}`), false)
		if err != nil {
			t.Fatal(err)
		}
		if page.Total != countCap || !page.TotalIsCapped {
			t.Errorf("total = %d, capped %t; want %d, capped", page.Total, page.TotalIsCapped, countCap)
		}
	})
	t.Run("EveryRecordedAnswer", func(t *testing.T) {
		for _, s := range seeds(t, replayDir, kindBodies) {
			// Both ways: every recorded answer decodes, with its genera and
			// without them.
			for _, genera := range []bool{false, true} {
				if _, err := decodeBodies(s.data, genera); err != nil {
					t.Errorf("%s, genera %t: %v", s.name, genera, err)
				}
			}
		}
	})
	t.Run("NotAnAnswer", func(t *testing.T) {
		for _, data := range []string{
			`[]`, `{"count":"many"}`, `{"results":{}}`, `{"results":[{"id64":-1}]}`,
			`{"results":[{"id64":1.5}]}`, `{"results":[{"updated_at":"yesterday"}]}`,
			`{"results":[{"materials":{}}]}`, `{"results":[{"materials":[{"name":"Iron","share":"lots"}]}]}`,
			`{"results":[{"signals":[{"name":"Biological","count":2.5}]}]}`,
			`{"results":[{"rings":[{"name":"A Ring","signals":{}}]}]}`, `{"results":[{"is_landable":"yes"}]}`,
		} {
			_, err := decodeBodies([]byte(data), false)
			if ce := asContract(t, err); ce.Source != sourceName {
				t.Errorf("%s: source = %q", data, ce.Source)
			}
		}
	})
}

// TestDecodeBodyValueLists checks that the body value lists decode from the
// recorded answers, with Spansh's own spellings, and that Names serves the
// three open vocabularies read from them.
func TestDecodeBodyValueLists(t *testing.T) {
	for _, c := range []struct {
		field listField
		count int
		holds []string
	}{
		{fieldMaterials, 25, []string{"Iron", "Polonium", "Tungsten"}},
		{fieldSignals, 21, []string{"Biological", "Geological", "Planetary Mining Location", "Painite"}},
		{fieldRingSignals, 30, []string{"Painite", "Platinum", "Low Temperature Diamonds"}},
		{fieldRings, 4, []string{"Icy", "Metal Rich", "Metallic", "Rocky"}},
		{fieldSubtype, 61, []string{"Earth-like world", "Water world", "Rocky body", "High metal content world"}},
		{fieldSystemPowerState, 4, []string{"Exploited", "Fortified", "Stronghold", "Unoccupied"}},
		{fieldSystemControllingPower, 12, []string{"A. Lavigny-Duval", "Jerome Archer", "Zemina Torval"}},
		// Exactly the 21 names genusNames gives, each once, so the mapping
		// and the list are one to one; no name for Radicoida.
		{fieldGenuses, 21, []string{
			"Aleoids", "Amphora Plants", "Anemones", "Bacterial", "Bark Mounds", "Brain Trees", "Cactoids",
			"Clypeus", "Conchas", "Crystalline Shards", "Electricae", "Fonticulus", "Fumerolas", "Fungoids",
			"Osseus", "Recepta", "Shrubs", "Stratum", "Tubers", "Tubus", "Tussocks",
		}},
	} {
		t.Run(c.field.name, func(t *testing.T) {
			list := recordedList(t, c.field)
			if len(list) != c.count {
				t.Errorf("%d values, want the %d recorded", len(list), c.count)
			}
			if c.field == fieldGenuses && !slices.Equal(slices.Sorted(slices.Values(list)), mapValues(genusNames)) {
				t.Errorf("the list %q is not the names genusNames gives", list)
			}
			for _, want := range c.holds {
				if !slices.Contains(list, want) {
					t.Errorf("the list lacks %q", want)
				}
			}
		})
	}
	t.Run("NamesServesThem", func(t *testing.T) {
		r := newReplay(t)
		ctx := context.Background()
		for v, field := range map[search.OpenVocabulary]listField{
			search.VocabMaterial: fieldMaterials, search.VocabRingHotspot: fieldRingSignals, search.VocabBodySubtype: fieldSubtype,
		} {
			for range 2 {
				got, err := r.client.Names(ctx, v)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, recordedList(t, field)) {
					t.Errorf("%s names = %q, want the recorded list's", v, got)
				}
			}
			if n := r.srv.RequestsTo(field.path()); n != 1 {
				t.Errorf("%d requests for the %s list, want 1", n, field)
			}
		}
		// The station lists of the same names are not touched.
		if n := r.srv.RequestsTo(stationFieldValuesPath + "materials"); n != 0 {
			t.Errorf("%d requests to the station path", n)
		}
	})
}

// TestIgnoredBodyFilterIsCaught serves, for the Polonium search, the answer
// Spansh gave when the materials filter was sent under a key it does not
// know: it ignored the filter and returned landable bodies with no Polonium.
// Through the real decoder and search.Service that must be a contract error
// with no rows.
func TestIgnoredBodyFilterIsCaught(t *testing.T) {
	r := newReplay(t)
	r.answerBodySearch(t, "polonium_landable", file(200, "bodies/materials_filter_ignored.json"))

	page, err := r.svc.Bodies(context.Background(), poloniumQuery(1))
	ce := asContract(t, err)
	wantDetail(t, ce, "does not list the material Polonium")
	if len(page.Bodies) != 0 {
		t.Errorf("%d rows returned with the error", len(page.Bodies))
	}
}

// TestMissingBodyMappedValueStopsSearch checks, one subtest per closed set,
// that a list lacking the string a value maps to stops the search with a
// contract error before any search request is sent.
func TestMissingBodyMappedValueStopsSearch(t *testing.T) {
	for _, c := range []struct {
		name    string
		field   listField
		edited  string // the recorded list, minus the string
		missing string
		value   string // the domain's value the error names
		query   search.BodyQuery
	}{
		{"BodySignal", fieldSignals, "signals_without_biological", `"Biological" is not in Spansh's signals list`,
			string(search.SignalBiological), bodyCases[1].query},
		{"RingType", fieldRings, "rings_without_metal_rich", `"Metal Rich" is not in Spansh's rings list`,
			string(search.RingMetalRich), bodyCases[3].query},
		{"SystemPowerState", fieldSystemPowerState, "system_power_state_without_unoccupied",
			`"Unoccupied" is not in Spansh's system_power_state list`, string(search.PowerStateUnoccupied),
			icyRingsInUnoccupiedSystemsQuery()},
		{"Genus", fieldGenuses, "genuses_without_bacterial", `"Bacterial" is not in Spansh's genuses list`,
			string(search.GenusBacterium), generaBacteriumOrFungoidaQuery()},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			r.answerGet(t, c.field.path(), "", file(200, "body_field_values/"+c.edited+".json"))

			page, err := r.svc.Bodies(context.Background(), c.query)
			ce := asContract(t, err)
			if ce.Source != sourceName {
				t.Errorf("source = %q, want %q", ce.Source, sourceName)
			}
			wantDetail(t, ce, c.missing)
			var missing *search.SourceValueMissingError
			if !errors.As(err, &missing) || missing.Value != c.value {
				t.Errorf("error = %v (%T), want a *search.SourceValueMissingError naming %q", err, err, c.value)
			}
			if len(page.Bodies) != 0 {
				t.Errorf("%d rows returned with the error", len(page.Bodies))
			}
			if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestBodySearchRejectsUnnormalisedQuery checks that a query the service did
// not prepare is reported rather than written: Bodies takes the service's
// queries only, so this is a caller's bug, not a contract error.
func TestBodySearchRejectsUnnormalisedQuery(t *testing.T) {
	c := seededClient(t)
	ctx := context.Background()
	// every returns the service's query asking for one of everything, with
	// change made to it.
	every := func(change func(*search.BodyQuery)) search.BodyQuery {
		q := servicedBody(t, search.BodyQuery{
			ReferenceSystem: "Sol",
			Subtypes:        []string{"Rocky body"},
			Materials:       []search.MaterialFilter{{Name: "Iron"}},
			Signals:         []search.SignalFilter{{Kind: search.SignalGeological}},
			Hotspots:        []search.HotspotFilter{{Mineral: "Platinum"}},
			RingTypes:       []search.RingType{search.RingRocky},

			SystemPowerStates:       []search.PowerState{search.PowerStateFortified},
			SystemControllingPowers: []string{"Yuri Grom"},
			Genera:                  []search.Genus{search.GenusStratum},
		})
		if _, _, err := c.bodySearch(ctx, q); err != nil {
			t.Fatalf("the service's own query: %v", err)
		}
		q.Subtypes, q.Materials = slices.Clone(q.Subtypes), slices.Clone(q.Materials)
		q.Signals, q.Hotspots, q.RingTypes = slices.Clone(q.Signals), slices.Clone(q.Hotspots), slices.Clone(q.RingTypes)
		q.SystemPowerStates, q.SystemControllingPowers = slices.Clone(q.SystemPowerStates), slices.Clone(q.SystemControllingPowers)
		q.Genera = slices.Clone(q.Genera)
		change(&q)
		return q
	}
	for name, q := range map[string]search.BodyQuery{
		"UnresolvedSubtype":                every(func(q *search.BodyQuery) { q.Subtypes[0] = "rocky body" }),
		"UnresolvedMaterial":               every(func(q *search.BodyQuery) { q.Materials[0].Name = "iron" }),
		"UnresolvedMineral":                every(func(q *search.BodyQuery) { q.Hotspots[0].Mineral = "platinum" }),
		"UnmappedSignal":                   every(func(q *search.BodyQuery) { q.Signals[0].Kind = "seismic" }),
		"UnmappedRingType":                 every(func(q *search.BodyQuery) { q.RingTypes[0] = "crystal" }),
		"SignalCountZero":                  every(func(q *search.BodyQuery) { q.Signals[0].MinCount = 0 }),
		"HotspotCountNegative":             every(func(q *search.BodyQuery) { q.Hotspots[0].MinCount = -1 }),
		"UnmappedSystemPowerState":         every(func(q *search.BodyQuery) { q.SystemPowerStates[0] = "contested" }),
		"UnresolvedSystemControllingPower": every(func(q *search.BodyQuery) { q.SystemControllingPowers[0] = "yuri grom" }),
		// Spansh's own name for a genus is not a domain value.
		"UnmappedGenus": every(func(q *search.BodyQuery) { q.Genera[0] = "Stratum" }),
	} {
		t.Run(name, func(t *testing.T) {
			_, _, err := c.bodySearch(ctx, q)
			if err == nil {
				t.Fatal("no error")
			}
			if isContract(err) {
				t.Errorf("error = %v; an unmapped value is the caller's bug, not Spansh's", err)
			}
		})
	}
}

// TestBodySearchErrors checks how a failed body search is reported: a 400 is
// a contract error and is not retried, and a value list that cannot be
// fetched stops the search before it is sent.
func TestBodySearchErrors(t *testing.T) {
	t.Run("400IsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerBodySearch(t, "polonium_landable", file(400, "errors/invalid_request.json"))

		_, err := r.svc.Bodies(context.Background(), poloniumQuery(1))
		ce := asContract(t, err)
		wantDetail(t, ce, "body search")
		if n := r.srv.RequestsTo(bodySearchPath); n != 1 {
			t.Errorf("%d searches sent, want 1: a 4xx is not retried", n)
		}
	})
	t.Run("ValueListRefusedIsContractError", func(t *testing.T) {
		r := newReplay(t)
		r.answerGet(t, fieldRings.path(), "", spanshtest.Answer{Status: 404})

		_, err := r.svc.Bodies(context.Background(), bodyCases[3].query)
		wantDetail(t, asContract(t, err), "rings value list")
		if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
			t.Errorf("%d searches sent, want none", n)
		}
	})
}
