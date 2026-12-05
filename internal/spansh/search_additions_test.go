package spansh

import (
	"context"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
)

// waterGeysers are the three strengths of water geysers, as Spansh's
// volcanism list spells them.
var waterGeysers = []string{"Major Water Geysers", "Water Geysers", "Minor Water Geysers"}

// noAtmosphere is the atmosphere of every star, and of a body with none.
const noAtmosphere = "No atmosphere"

// TestSearchAdditionFilterBuilders checks that each filter this cycle adds is
// built in exactly the shape verified against the live service, one subtest
// per row of the filter table, and that a false switch, an empty name or an
// empty list writes nothing. Each request is built from the query
// search.Service hands to the source, so the names are Spansh's own
// spellings.
func TestSearchAdditionFilterBuilders(t *testing.T) {
	t.Run("volcanism", func(t *testing.T) {
		// Any of them: one group, in Spansh's spelling, each strength a value
		// of its own.
		b := buildBody(t, search.BodyQuery{
			ReferenceSystem: "Sol",
			Volcanism:       []string{"major water geysers", "Water Geysers", " minor  water geysers "},
		})
		sameJSON(t, b.filter(t, "volcanism_type"), `{"value":["Major Water Geysers","Water Geysers","Minor Water Geysers"]}`)
		b.onlyFilters(t, "volcanism_type")
	})
	t.Run("atmospheres", func(t *testing.T) {
		b := buildBody(t, search.BodyQuery{
			ReferenceSystem: "Sol",
			Atmospheres:     []string{"thin ammonia", "No Atmosphere"},
		})
		sameJSON(t, b.filter(t, "atmosphere"), `{"value":["Thin Ammonia","No atmosphere"]}`)
		b.onlyFilters(t, "atmosphere")
	})
	t.Run("station_name", func(t *testing.T) {
		// The name the service resolved, written as given: the filter is exact.
		b := build(t, search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: "Jameson Memorial"})
		sameJSON(t, b.filter(t, "name"), `{"value":["Jameson Memorial"]}`)
		b.onlyFilters(t, "name", "type")
	})
	t.Run("reference_system_only", func(t *testing.T) {
		// On a station, body or star search: the system_name filter, holding
		// the canonical reference name as given, capitals included.
		s := build(t, search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", ReferenceSystemOnly: true})
		sameJSON(t, s.filter(t, "system_name"), `{"value":["Shinrarta Dezhra"]}`)
		s.onlyFilters(t, "system_name", "type")

		b := buildBody(t, search.BodyQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true})
		sameJSON(t, b.filter(t, "system_name"), `{"value":["Sol"]}`)
		b.onlyFilters(t, "system_name")

		st := buildStar(t, search.StarQuery{ReferenceSystem: "Achenar", ReferenceSystemOnly: true})
		sameJSON(t, st.filter(t, "system_name"), `{"value":["Achenar"]}`)
		st.onlyFilters(t, "system_name", "type")

		// A distance limit is sent beside it: neither replaces the other.
		b = buildBody(t, search.BodyQuery{ReferenceSystem: "Sol", MaxDistanceLY: 10, ReferenceSystemOnly: true})
		sameJSON(t, b.filter(t, "distance"), `{"min":0,"max":10}`)
		b.onlyFilters(t, "distance", "system_name")
	})
	t.Run("reference_system_only_on_systems", func(t *testing.T) {
		// A system row is the system itself, so its own name is filtered on.
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Achenar", ReferenceSystemOnly: true})
		sameJSON(t, b.filter(t, "name"), `{"value":["Achenar"]}`)
		b.onlyFilters(t, "name")
	})
	t.Run("unset_writes_nothing", func(t *testing.T) {
		build(t, search.StationQuery{ReferenceSystem: "Sol", StationName: "  "}).onlyFilters(t, "type")
		buildBody(t, search.BodyQuery{ReferenceSystem: "Sol", Volcanism: []string{}, Atmospheres: []string{}}).onlyFilters(t)
		buildStar(t, search.StarQuery{ReferenceSystem: "Sol"}).onlyFilters(t, "type")
		buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol"}).onlyFilters(t)
		if f := inReference(false, "Sol"); f != nil {
			t.Errorf("inReference(false) = %+v, want no filter", f)
		}
	})
}

// placed is where a row of an answer is: its system, and its distance from
// the reference system.
type placed struct {
	system     string
	distanceLY float64
}

// placedSearch runs one search through svc and returns where its rows are.
type placedSearch func(context.Context, *search.Service) ([]placed, error)

// stationsNamedQuery is a search for Jameson Memorial, the name written as a
// caller might, from Shinrarta Dezhra.
func stationsNamedQuery() search.StationQuery {
	return search.StationQuery{ReferenceSystem: "Shinrarta Dezhra", StationName: "jameson memorial", Limit: 3}
}

// volcanismAndAtmosphereQuery is scenario B4's search with a page of 3:
// landable bodies within 100 ly of Sol with water geysers of any strength
// and no atmosphere.
func volcanismAndAtmosphereQuery() search.BodyQuery {
	return search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100, Landable: landable(true), Limit: 3,
		Volcanism: waterGeysers, Atmospheres: []string{noAtmosphere},
	}
}

// The searches of this cycle's golden set, each a placedSearch. The four
// kept inside Sol are run live too.
var (
	bodiesVolcanismAndAtmosphere placedSearch = func(ctx context.Context, svc *search.Service) ([]placed, error) {
		p, err := svc.Bodies(ctx, volcanismAndAtmosphereQuery())
		return bodiesPlaced(p), err
	}
	stationsNamed placedSearch = func(ctx context.Context, svc *search.Service) ([]placed, error) {
		p, err := svc.Stations(ctx, stationsNamedQuery())
		return stationsPlaced(p), err
	}
	stationsInSol placedSearch = func(ctx context.Context, svc *search.Service) ([]placed, error) {
		p, err := svc.Stations(ctx, search.StationQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true, Limit: 3})
		return stationsPlaced(p), err
	}
	bodiesInSol placedSearch = func(ctx context.Context, svc *search.Service) ([]placed, error) {
		p, err := svc.Bodies(ctx, search.BodyQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true, Limit: 3})
		return bodiesPlaced(p), err
	}
	systemsInSol placedSearch = func(ctx context.Context, svc *search.Service) ([]placed, error) {
		p, err := svc.Systems(ctx, search.SystemQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true, Limit: 3})
		var out []placed
		for _, s := range p.Systems {
			out = append(out, placed{s.Name, s.DistanceLY})
		}
		return out, err
	}
	starsInSol placedSearch = func(ctx context.Context, svc *search.Service) ([]placed, error) {
		p, err := svc.Stars(ctx, search.StarQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true, Limit: 3})
		var out []placed
		for _, s := range p.Stars {
			out = append(out, placed{s.SystemName, s.DistanceLY})
		}
		return out, err
	}
)

func bodiesPlaced(p search.BodyPage) []placed {
	var out []placed
	for _, b := range p.Bodies {
		out = append(out, placed{b.SystemName, b.DistanceLY})
	}
	return out
}

func stationsPlaced(p search.StationPage) []placed {
	var out []placed
	for _, s := range p.Stations {
		out = append(out, placed{s.SystemName, s.DistanceLY})
	}
	return out
}

// inSolSearches are the four searches kept inside Sol, one of each kind.
var inSolSearches = []struct {
	name string
	run  placedSearch
	path string // the search's path
}{
	{"stations_in_reference_system", stationsInSol, stationSearchPath},
	{"bodies_in_reference_system", bodiesInSol, bodySearchPath},
	{"systems_in_reference_system", systemsInSol, systemSearchPath},
	{"stars_in_reference_system", starsInSol, bodySearchPath},
}

// TestSearchAdditionRequestsMatchGolden runs each search of this cycle's
// golden set through search.Service and the adapter. The replay server fails
// the test when a request body differs from its golden file; the recorded
// answer must then decode and pass verification.
func TestSearchAdditionRequestsMatchGolden(t *testing.T) {
	cases := append([]struct {
		name string
		run  placedSearch
		path string
	}{
		{"bodies_volcanism_and_atmosphere", bodiesVolcanismAndAtmosphere, bodySearchPath},
		{"stations_named", stationsNamed, stationSearchPath},
	}, inSolSearches...)
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			rows, err := c.run(context.Background(), r.svc)
			if err != nil {
				t.Fatalf("search: %v", err)
			}
			if len(rows) == 0 {
				t.Fatal("no rows; every recorded answer of this set has some")
			}
			if n := r.srv.RequestsTo(c.path); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
			// A search kept inside Sol has every row in Sol, at distance 0.
			if strings.HasSuffix(c.name, "_in_reference_system") {
				for i, p := range rows {
					if p != (placed{"Sol", 0}) {
						t.Errorf("row %d is in %q at %g ly, want Sol at 0", i, p.system, p.distanceLY)
					}
				}
			}
			t.Logf("rows at %+v", rows)
		})
	}
	t.Run("lookups_and_lists", func(t *testing.T) {
		// The named search looks the name up once; the volcanism and
		// atmosphere lists are each fetched once, shared by the service's
		// names and the adapter's checks.
		r := newReplay(t)
		ctx := context.Background()
		page, err := r.svc.Stations(ctx, stationsNamedQuery())
		if err != nil {
			t.Fatal(err)
		}
		if len(page.Stations) != 1 || page.Stations[0].Name != "Jameson Memorial" || page.Stations[0].SystemName != "Shinrarta Dezhra" {
			t.Errorf("stations = %+v, want Jameson Memorial in Shinrarta Dezhra", page.Stations)
		}
		if n := r.srv.RequestsTo(stationNameLookupPath); n != 1 {
			t.Errorf("%d station name lookups, want 1", n)
		}
		if _, err := r.svc.Bodies(ctx, volcanismAndAtmosphereQuery()); err != nil {
			t.Fatal(err)
		}
		for _, f := range []listField{fieldVolcanism, fieldAtmosphere} {
			if n := r.srv.RequestsTo(f.path()); n != 1 {
				t.Errorf("%d requests for the %s list, want 1", n, f)
			}
		}
	})
}

// TestDecodeVolcanismAndAtmosphereLists checks that the two new value lists
// decode from their recorded answers, whole, with the values the find_bodies
// description and scenario B4 name, and that Names serves each for its
// vocabulary, fetching it once.
func TestDecodeVolcanismAndAtmosphereLists(t *testing.T) {
	for _, c := range []struct {
		name  string
		field listField
		count int
		holds []string
	}{
		{"volcanism", fieldVolcanism, 22, append([]string{"No volcanism"}, waterGeysers...)},
		{"atmosphere", fieldAtmosphere, 78, []string{noAtmosphere, "Ammonia", "Thin Ammonia", "Thick Ammonia"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			list := recordedList(t, c.field)
			if len(list) != c.count {
				t.Errorf("%d values, want the %d recorded", len(list), c.count)
			}
			for _, want := range c.holds {
				if !slices.Contains(list, want) {
					t.Errorf("the list lacks %q", want)
				}
			}
		})
	}
	for _, c := range []struct {
		name  string
		vocab search.OpenVocabulary
		field listField
	}{
		{"names_volcanism", search.VocabVolcanism, fieldVolcanism},
		{"names_atmosphere", search.VocabAtmosphere, fieldAtmosphere},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			for range 2 {
				got, err := r.client.Names(context.Background(), c.vocab)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(got, recordedList(t, c.field)) {
					t.Errorf("%s names = %q, want the recorded list's", c.vocab, got)
				}
			}
			if n := r.srv.RequestsTo(c.field.path()); n != 1 || r.srv.Requests() != 1 {
				t.Errorf("%d requests for the %s list of %d in all, want the one", n, c.field, r.srv.Requests())
			}
		})
	}
}

// TestUnresolvedVolcanismOrAtmosphereIsRefused checks that a volcanism or
// atmosphere name that did not come through Names, here one in the wrong
// capitals, is refused before the search is sent. It is the caller's bug,
// not Spansh's, so it is not a contract error.
func TestUnresolvedVolcanismOrAtmosphereIsRefused(t *testing.T) {
	ctx := context.Background()
	for name, change := range map[string]func(*search.BodyQuery){
		"volcanism":  func(q *search.BodyQuery) { q.Volcanism[1] = "water geysers" },
		"atmosphere": func(q *search.BodyQuery) { q.Atmospheres[0] = "no atmosphere" },
	} {
		t.Run(name, func(t *testing.T) {
			q := servicedBody(t, volcanismAndAtmosphereQuery())
			q.Volcanism, q.Atmospheres = slices.Clone(q.Volcanism), slices.Clone(q.Atmospheres)
			change(&q)
			r := newReplay(t)
			_, err := r.client.Bodies(ctx, q)
			if err == nil {
				t.Fatal("no error")
			}
			if _, ok := err.(*search.SourceContractError); ok {
				t.Errorf("error = %v; an unresolved name is the caller's bug, not Spansh's", err)
			}
			if n := r.srv.RequestsTo(bodySearchPath); n != 0 {
				t.Errorf("%d searches sent, want none", n)
			}
		})
	}
}

// TestDecodeBodyVolcanismAndAtmosphere checks that recorded body rows decode
// with their volcanism and atmosphere as Spansh names them, and that a row
// with no volcanism_type key decodes with no volcanism.
func TestDecodeBodyVolcanismAndAtmosphere(t *testing.T) {
	t.Run("both", func(t *testing.T) {
		for _, c := range []struct {
			file, body, volcanism, atmosphere string
			row                               int
		}{
			{"bodies_volcanism_and_atmosphere.json", "Actaea", "Major Water Geysers", noAtmosphere, 0},
			{"bodies_volcanism_and_atmosphere.json", "Persephone", "Water Geysers", noAtmosphere, 1},
			{"bodies_in_reference_system.json", "Pluto", "Minor Methane Magma", "Thin Methane", 2},
		} {
			b := decodeBodyFile(t, c.file).Bodies[c.row]
			if b.Name != c.body || b.Volcanism != c.volcanism || b.Atmosphere != c.atmosphere {
				t.Errorf("%s row %d = %q, volcanism %q, atmosphere %q; want %q, %q, %q",
					c.file, c.row, b.Name, b.Volcanism, b.Atmosphere, c.body, c.volcanism, c.atmosphere)
			}
		}
	})
	t.Run("no_volcanism_recorded", func(t *testing.T) {
		const file = "bodies_in_reference_system.json"
		// The recorded row has an atmosphere and no volcanism_type key.
		var recorded struct {
			Results []map[string]json.RawMessage `json:"results"`
		}
		if err := json.Unmarshal(readFile(t, "responses/bodies/"+file), &recorded); err != nil {
			t.Fatal(err)
		}
		if _, ok := recorded.Results[0]["volcanism_type"]; ok {
			t.Fatal("the recorded row has a volcanism_type key; the test proves nothing")
		}
		b := decodeBodyFile(t, file).Bodies[0]
		if b.Name != "Oberon" || b.Volcanism != "" || b.Atmosphere != noAtmosphere {
			t.Errorf("row 0 = %q, volcanism %q, atmosphere %q; want Oberon with no volcanism and %q",
				b.Name, b.Volcanism, b.Atmosphere, noAtmosphere)
		}
	})
}

// TestIgnoredSearchAdditionIsCaught serves, for a search with one of this
// cycle's filters, an answer in which Spansh ignored that filter. Through the
// real decoder and search.Service each must be a contract error with no
// rows. The volcanism and atmosphere answers are what Spansh gave when the
// filter was sent under a key it does not know. The others are the recorded
// answers to the same searches without the filter, which is what Spansh
// gives when it ignores one.
func TestIgnoredSearchAdditionIsCaught(t *testing.T) {
	ctx := context.Background()
	interstellarFactors := func(change func(*search.StationQuery)) search.StationQuery {
		q := interstellarFactorsQuery()
		change(&q)
		return q
	}
	for _, c := range []struct {
		name   string
		answer func(t *testing.T, r replay)
		run    func(svc *search.Service) (rows int, err error)
		detail string
	}{
		{"volcanism", func(t *testing.T, r replay) {
			r.answerBodySearch(t, "water_geysers", file(200, "bodies/volcanism_filter_ignored.json"))
		}, func(svc *search.Service) (int, error) {
			p, err := svc.Bodies(ctx, search.BodyQuery{
				ReferenceSystem: "Sol", MaxDistanceLY: 30, Landable: landable(true), Limit: 3,
				Volcanism: []string{"water geysers"},
			})
			return len(p.Bodies), err
		}, `has no volcanism recorded, and one of ["Water Geysers"] was asked for`},
		{"atmosphere", func(t *testing.T, r replay) {
			r.answerBodySearch(t, "thin_ammonia", file(200, "bodies/atmosphere_filter_ignored.json"))
		}, func(svc *search.Service) (int, error) {
			p, err := svc.Bodies(ctx, search.BodyQuery{
				ReferenceSystem: "Sol", MaxDistanceLY: 30, Landable: landable(true), Limit: 3,
				Atmospheres: []string{"thin ammonia"},
			})
			return len(p.Bodies), err
		}, `atmosphere "No atmosphere" is not one of ["Thin Ammonia"]`},
		{"station_name", func(t *testing.T, r replay) {
			r.answerSearch(t, "interstellar_factors_named", file(200, "stations/interstellar_factors.json"))
		}, func(svc *search.Service) (int, error) {
			p, err := svc.Stations(ctx, interstellarFactors(func(q *search.StationQuery) { q.StationName = "jameson memorial" }))
			return len(p.Stations), err
		}, `the station "Jameson Memorial" was asked for`},
		{"stations_reference_system_only", func(t *testing.T, r replay) {
			r.answerSearch(t, "interstellar_factors_in_reference_system", file(200, "stations/interstellar_factors.json"))
		}, func(svc *search.Service) (int, error) {
			p, err := svc.Stations(ctx, interstellarFactors(func(q *search.StationQuery) { q.ReferenceSystemOnly = true }))
			return len(p.Stations), err
		}, `only the reference system "Sol" was asked for`},
		{"bodies_reference_system_only", func(t *testing.T, r replay) {
			r.answerBodySearch(t, "polonium_landable_in_reference_system", file(200, "bodies/polonium_landable.json"))
		}, func(svc *search.Service) (int, error) {
			q := poloniumQuery(1)
			q.ReferenceSystemOnly = true
			p, err := svc.Bodies(ctx, q)
			return len(p.Bodies), err
		}, `only the reference system "Sol" was asked for`},
		{"systems_reference_system_only", func(t *testing.T, r replay) {
			r.answerSystemSearch(t, "boom_in_reference_system", file(200, "system_search/boom.json"))
		}, func(svc *search.Service) (int, error) {
			q := systemCases[0].query
			q.ReferenceSystemOnly = true
			p, err := svc.Systems(ctx, q)
			return len(p.Systems), err
		}, `only the reference system "Sol" was asked for`},
	} {
		t.Run(c.name, func(t *testing.T) {
			r := newReplay(t)
			c.answer(t, r)
			rows, err := c.run(r.svc)
			ce := asContract(t, err)
			wantDetail(t, ce, c.detail)
			if rows != 0 {
				t.Errorf("%d rows returned with the error", rows)
			}
		})
	}
}
