package spansh

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// rowFilterCase is one recorded search by a filter on what a row shows. Its
// golden body and answer are requests/<kind>/<golden>.json and
// responses/<kind>/<golden>.json. The live tests run the same queries against
// the real Spansh.
type rowFilterCase struct {
	name   string // the subtest's name
	golden string
	// sentAt is when it was sent to Spansh, as the manifest's note gives it.
	// It is the clock its replay runs on: the window of a search with one
	// starts after the set's recorded_at, so these cases are in no list whose
	// tests run on that clock.
	sentAt time.Time
	// run asks svc the search, and returns how many rows its page holds.
	run func(ctx context.Context, svc *search.Service) (int, error)
}

// recordsSince is the updated_after of the recorded searches with one.
var recordsSince = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// stationsOf, bodiesOf and starsOf are the run of a case that asks q.
func stationsOf(q search.StationQuery) func(context.Context, *search.Service) (int, error) {
	return func(ctx context.Context, svc *search.Service) (int, error) {
		p, err := svc.Stations(ctx, q)
		return len(p.Stations), err
	}
}

func bodiesOf(q search.BodyQuery) func(context.Context, *search.Service) (int, error) {
	return func(ctx context.Context, svc *search.Service) (int, error) {
		p, err := svc.Bodies(ctx, q)
		return len(p.Bodies), err
	}
}

func starsOf(q search.StarQuery) func(context.Context, *search.Service) (int, error) {
	return func(ctx context.Context, svc *search.Service) (int, error) {
		p, err := svc.Stars(ctx, q)
		return len(p.Stars), err
	}
}

// sentOn26 is the given second of 10:31 UTC on 2026-12-26, the minute the
// recorded searches of rowFilterCases were sent in.
func sentOn26(second int) time.Time { return time.Date(2026, 12, 26, 10, 31, second, 0, time.UTC) }

// ptr returns a pointer to v.
func ptr[T any](v T) *T { return &v }

// rowFilterCases are the recorded searches by a filter on what a row shows,
// all from Sol, with a page of 3.
var rowFilterCases = []rowFilterCase{
	{"SellGoldAboveAPrice", "sell_gold_above_a_price", sentOn26(5), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinPrice: ptr(50000)},
	})},
	{"PulseLaserUnderAPrice", "pulse_laser_under_a_price", sentOn26(10), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		Modules: []search.ModuleFilter{{Name: "Pulse Laser", Class: ptr(1), Rating: "F", MaxPrice: ptr(2100)}},
	})},
	{"FederationStations", "federation_stations", sentOn26(15), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		Allegiances: []search.Allegiance{search.AllegianceFederation},
	})},
	{"IndependentStations", "independent_stations", sentOn26(21), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		Allegiances: []search.Allegiance{search.AllegianceIndependent},
	})},
	{"StarTypeUpdatedSince", "star_type_updated_since", sentOn26(26), bodiesOf(search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		BodyType: search.BodyTypeStar, UpdatedAfter: recordsSince,
	})},
	{"StarsByClass", "stars_by_class", sentOn26(37), starsOf(search.StarQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		SpectralClasses: []string{"m5", "M4"}, LuminosityClasses: []string{"va", "V"},
	})},
}

// TestRowFilterRequestsMatchGolden runs each recorded search by a filter on
// what a row shows through search.Service and the adapter, on a clock stopped
// at the time it was sent. The replay server fails the test when the request
// body differs from its golden file; the recorded answer must then decode,
// pass verification and give its three rows.
func TestRowFilterRequestsMatchGolden(t *testing.T) {
	for _, c := range rowFilterCases {
		t.Run(c.name, func(t *testing.T) {
			r := newReplayAt(t, c.sentAt)
			rows, err := c.run(context.Background(), r.svc)
			if err != nil {
				t.Fatal(err)
			}
			if rows != 3 {
				t.Errorf("%d rows, want the 3 recorded", rows)
			}
			if n := r.srv.RequestsTo(stationSearchPath) + r.srv.RequestsTo(bodySearchPath); n != 1 {
				t.Errorf("%d searches sent, want 1", n)
			}
		})
	}
}

// TestRowFilterBuilders checks that each filter on what a row shows is built
// in exactly the shape measured against the live service, and that a price
// stands in the entry of the offer it is about.
func TestRowFilterBuilders(t *testing.T) {
	t.Run("market_price_and_quantity", func(t *testing.T) {
		b := build(t, search.StationQuery{ReferenceSystem: "Sol",
			Market: &search.MarketFilter{Commodity: "tritium", Side: search.SideBuy, MinQuantity: 100, MaxPrice: ptr(51000)}})
		sameJSON(t, b.filter(t, "market"), `[{"name":"Tritium",
			"supply":{"comparison":"<=>","value":[100,999999999]},
			"buy_price":{"comparison":"<=>","value":[1,51000]}}]`)
		b = build(t, search.StationQuery{ReferenceSystem: "Sol",
			Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinPrice: ptr(50000)}})
		sameJSON(t, b.filter(t, "market"), `[{"name":"Gold",
			"demand":{"comparison":"<=>","value":[2,999999999]},
			"sell_price":{"comparison":"<=>","value":[50000,999999999]}}]`)
		// With no price nothing is written for one.
		b = build(t, search.StationQuery{ReferenceSystem: "Sol", Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell}})
		sameJSON(t, b.filter(t, "market"), `[{"name":"Gold","demand":{"comparison":"<=>","value":[2,999999999]}}]`)
	})
	t.Run("rare_good", func(t *testing.T) {
		q := search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true,
			RareGood: &search.RareGoodFilter{Commodity: "indi bourbon", MinQuantity: 5, MaxPrice: ptr(200)}}
		b := build(t, q)
		sameJSON(t, b.filter(t, "marketplace"), `[{"is_home_station":{"value":true},"is_rare":{"value":true},
			"commodity":{"value":["Indi Bourbon"]},
			"supply":{"comparison":"<=>","value":[5,999999999]},
			"buy_price":{"comparison":"<=>","value":[1,200]}}]`)
		b.onlyFilters(t, "marketplace", "market_updated_at", "type")

		// Each alone, and nothing written for what is not given.
		q.RareGood = &search.RareGoodFilter{Commodity: "Indi Bourbon"}
		sameJSON(t, build(t, q).filter(t, "marketplace"),
			`[{"is_home_station":{"value":true},"is_rare":{"value":true},"commodity":{"value":["Indi Bourbon"]}}]`)
		q.RareGood = nil
		sameJSON(t, build(t, q).filter(t, "marketplace"), `[{"is_home_station":{"value":true},"is_rare":{"value":true}}]`)
	})
	t.Run("ship_price", func(t *testing.T) {
		q := search.StationQuery{ReferenceSystem: "Sol", Ships: []string{"python", "anaconda"}, MaxShipPrice: ptr(50000000)}
		sameJSON(t, build(t, q).filter(t, "ships"), `[
			{"name":{"value":["Python"]},"price":{"comparison":"<=>","value":[1,50000000]}},
			{"name":{"value":["Anaconda"]},"price":{"comparison":"<=>","value":[1,50000000]}}]`)
		q.MaxShipPrice = nil
		sameJSON(t, build(t, q).filter(t, "ships"), `[{"name":{"value":["Python"]}},{"name":{"value":["Anaconda"]}}]`)
	})
	t.Run("module_price", func(t *testing.T) {
		b := build(t, search.StationQuery{ReferenceSystem: "Sol", Modules: []search.ModuleFilter{
			{Name: "pulse laser", Class: ptr(1), Rating: "F", MaxPrice: ptr(2100)}, {Name: "Fuel Scoop"}}})
		sameJSON(t, b.filter(t, "modules"), `[
			{"name":{"value":["Pulse Laser"]},"class":{"value":[1]},"rating":{"value":["F"]},
			 "price":{"comparison":"<=>","value":[1,2100]}},
			{"name":{"value":["Fuel Scoop"]}}]`)
	})
	t.Run("station_independent", func(t *testing.T) {
		b := build(t, search.StationQuery{ReferenceSystem: "Sol", Allegiances: []search.Allegiance{search.AllegianceIndependent}})
		sameJSON(t, b.filter(t, "allegiance"), `{"value":null}`)
		b = build(t, search.StationQuery{ReferenceSystem: "Sol",
			Allegiances: []search.Allegiance{search.AllegiancePilotsFederation, search.AllegianceEmpire}})
		sameJSON(t, b.filter(t, "allegiance"), `{"value":["Pilots Federation","Empire"]}`)
		b.onlyFilters(t, "allegiance", "type")
	})
	t.Run("station_body", func(t *testing.T) {
		// The id is above 2^53 and stands as the lookup gave it; the body's
		// name is not sent, since Spansh ignores a filter on it.
		b := build(t, search.StationQuery{ReferenceSystem: "Sol", BodyName: "Mercury"})
		sameJSON(t, b.filter(t, "body_id64"), `{"value":[36028807496337771]}`)
		b.onlyFilters(t, "body_id64", "type")
	})
	t.Run("body_name", func(t *testing.T) {
		// Always a list, though the name is one: Spansh reads one string as
		// words.
		const want = `{"value":["Shinrarta Dezhra A 1"]}`
		b := buildBody(t, search.BodyQuery{ReferenceSystem: "Sol", BodyName: "Shinrarta Dezhra A 1"})
		sameJSON(t, b.filter(t, "name"), want)
		b.onlyFilters(t, "name")
		b = buildStar(t, search.StarQuery{ReferenceSystem: "Sol", StarName: "Shinrarta Dezhra A 1"})
		sameJSON(t, b.filter(t, "name"), want)
		b.onlyFilters(t, "name", "type")

		q, err := search.BodyQuery{ReferenceSystem: "Sol", BodyName: "Example 1",
			NamedBodies: []search.NamedBody{{ID: 1, Name: "Example 1"}, {ID: 2, Name: "EXAMPLE 1"}, {ID: 3, Name: "Example 1"}}}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		req, _, err := seededClient(t).bodySearch(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		sameJSON(t, marshalBuilt(t, req).filter(t, "name"), `{"value":["Example 1","EXAMPLE 1"]}`)
	})
}

// overlayFS is a set of recorded files with files laid over it.
type overlayFS struct {
	fs.FS
	over fstest.MapFS
}

func (o overlayFS) Open(name string) (fs.File, error) {
	if _, ok := o.over[name]; ok {
		return o.over.Open(name)
	}
	return o.FS.Open(name)
}

// ignoringReplay is newReplayAt with one search answered as if Spansh had
// ignored a filter of it: request, the body the adapter builds, is answered at
// path with the recorded answer responses/<answer>.
func ignoringReplay(t *testing.T, now time.Time, path string, request any, answer string) replay {
	t.Helper()
	const golden = "requests/ignored.json"
	body, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	srv := spanshtest.New(t, overlayFS{os.DirFS(replayDir), fstest.MapFS{golden: {Data: body}}}, spanshtest.Options{})
	srv.Handle(spanshtest.Route{Method: "POST", Path: path, Body: golden, Answers: []spanshtest.Answer{file(200, answer)}})
	client := New(upstream.New(upstream.Options{UserAgent: "elite-mcp-test", Clock: instantClock{}}), srv.URL()+"/")
	return replay{srv: srv, client: client, svc: search.NewService(client, func() time.Time { return now })}
}

// TestIgnoredRowFilterIsCaught checks that a filter on what a row shows that
// Spansh ignored is caught: each search is answered with the recorded answer
// of a search without it, and must fail with a contract error that says what
// was broken, and give no row.
func TestIgnoredRowFilterIsCaught(t *testing.T) {
	type outcome struct {
		rows int
		err  error
	}
	ctx := context.Background()
	stations := func(q search.StationQuery, now time.Time, answer string) func(*testing.T) outcome {
		return func(t *testing.T) outcome {
			q.ReferenceSystem = "Sol"
			req, _, err := seededClient(t).stationSearch(ctx, serviced(t, q, now))
			if err != nil {
				t.Fatal(err)
			}
			p, err := ignoringReplay(t, now, stationSearchPath, req, answer).svc.Stations(ctx, q)
			return outcome{len(p.Stations), err}
		}
	}
	bodies := func(q search.BodyQuery, now time.Time, answer string) func(*testing.T) outcome {
		return func(t *testing.T) outcome {
			q.ReferenceSystem = "Sol"
			src := recordedSource(t)
			if _, err := search.NewService(src, func() time.Time { return now }).Bodies(ctx, q); err != nil {
				t.Fatal(err)
			}
			if q.BodyName != "" {
				// The replay's lookup gives the one body of the name; src gives
				// back the name as typed.
				src.gotBody.BodyName, src.gotBody.NamedBodies = "Mercury", []search.NamedBody{{ID: namedBodyID, Name: "Mercury"}}
			}
			req, _, err := seededClient(t).bodySearch(ctx, *src.gotBody)
			if err != nil {
				t.Fatal(err)
			}
			p, err := ignoringReplay(t, now, bodySearchPath, req, answer).svc.Bodies(ctx, q)
			return outcome{len(p.Bodies), err}
		}
	}
	stars := func(q search.StarQuery, answer string) func(*testing.T) outcome {
		return func(t *testing.T) outcome {
			q.ReferenceSystem = "Sol"
			req, err := seededClient(t).starSearch(ctx, servicedStar(t, q))
			if err != nil {
				t.Fatal(err)
			}
			p, err := ignoringReplay(t, sentOn26(37), bodySearchPath, req, answer).svc.Stars(ctx, q)
			return outcome{len(p.Stars), err}
		}
	}
	for _, c := range []struct {
		name   string
		run    func(*testing.T) outcome
		detail string
	}{
		{"price", stations(search.StationQuery{Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinPrice: ptr(61000)}},
			sentOn26(5), "stations/sell_gold_above_a_price.json"), "the sell price 60996 is below the least of 61000"},
		{"rare_good", stations(search.StationQuery{HomeRareGoods: true, RareGood: &search.RareGoodFilter{Commodity: "Indi Bourbon"}},
			rareGoodsRecordedAt, "stations/rare_goods_near_sol.json"), "none of the 2 rare goods that come from it is Indi Bourbon"},
		{"ship_price", stations(search.StationQuery{Ships: []string{"Anaconda"}, MaxShipPrice: ptr(1000)},
			builderNow, "stations/anaconda.json"), "does not sell the ship Anaconda, at most 1000 credits"},
		{"module_price", stations(search.StationQuery{Modules: []search.ModuleFilter{{Name: "Pulse Laser", Class: ptr(1), Rating: "F", MaxPrice: ptr(1800)}}},
			sentOn26(10), "stations/pulse_laser_under_a_price.json"), "Pulse Laser, class 1, rating F, at most 1800 credits"},
		{"station_allegiance", stations(search.StationQuery{Allegiances: []search.Allegiance{search.AllegianceFederation}},
			sentOn26(21), "stations/independent_stations.json"), "does not answer [federation]"},
		{"station_independent", stations(search.StationQuery{Allegiances: []search.Allegiance{search.AllegianceIndependent}},
			sentOn26(15), "stations/federation_stations.json"), `allegiance "federation" ("") does not answer [independent]`},
		{"station_body", stations(search.StationQuery{BodyName: "mercury"},
			sentOn26(15), "stations/federation_stations.json"), `is on the body "Iapetus"`},
		{"body_name", bodies(search.BodyQuery{BodyName: "mercury"},
			sentOn26(26), "bodies/earth_like_world.json"), `is named "Earth"`},
		{"body_type", bodies(search.BodyQuery{BodyType: search.BodyTypePlanet},
			sentOn26(26), "bodies/star_type_updated_since.json"), `is of the type "star"`},
		{"spectral_class", stars(search.StarQuery{SpectralClasses: []string{"M5"}},
			"bodies/stars_by_class.json"), `spectral class "M4" is not one of ["M5"]`},
		{"luminosity_class", stars(search.StarQuery{LuminosityClasses: []string{"Va"}},
			"bodies/stars_by_class.json"), `luminosity class "V" is not one of ["Va"]`},
		{"record_time", bodies(search.BodyQuery{UpdatedAfter: time.Date(2026, 12, 26, 9, 0, 0, 0, time.UTC)},
			sentOn26(26), "bodies/star_type_updated_since.json"), "2026-12-26T05:15:51Z"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := c.run(t)
			wantDetail(t, asContract(t, got.err), c.detail)
			if got.rows != 0 {
				t.Errorf("%d rows returned with the error", got.rows)
			}
		})
	}
}

// TestMissingRowFilterValueStopsSearch checks that a value of the stations'
// allegiances or the body types that Spansh's list no longer holds stops the
// request before it is sent.
func TestMissingRowFilterValueStopsSearch(t *testing.T) {
	ctx := context.Background()
	without := func(t *testing.T, f listField, v string) *Client {
		return seededClientEditing(t, func(lists map[listField][]string) {
			if list, ok := lists[f]; ok {
				lists[f] = dropping(t, v)(slices.Clone(list))
			}
		})
	}
	for _, c := range []struct {
		name    string
		field   listField
		missing string
		value   string // the domain's value
		run     func(*testing.T, *Client) error
	}{
		{"station_allegiance", fieldStationAllegiance, "Empire", string(search.AllegianceEmpire), func(t *testing.T, c *Client) error {
			_, _, err := c.stationSearch(ctx, serviced(t, search.StationQuery{ReferenceSystem: "Sol", Allegiances: []search.Allegiance{search.AllegianceEmpire}}, builderNow))
			return err
		}},
		{"body_type", fieldBodyType, "Planet", string(search.BodyTypePlanet), func(t *testing.T, c *Client) error {
			_, _, err := c.bodySearch(ctx, servicedBody(t, search.BodyQuery{ReferenceSystem: "Sol", BodyType: search.BodyTypePlanet}))
			return err
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			err := c.run(t, without(t, c.field, c.missing))
			wantDetail(t, asContract(t, err), `"`+c.missing+`" is not in Spansh's `)
			var missing *search.SourceValueMissingError
			if !errors.As(err, &missing) || missing.Value != c.value {
				t.Errorf("error = %v, want one that names the value %q", err, c.value)
			}
		})
	}
}

// TestRowFiltersNotFromServiceAreRefused checks that a query that did not come
// from search.Service, with a record time and no window, a station's body and
// no id, a name not in Spansh's spelling, or independent beside another
// allegiance, is refused as the caller's bug and not as a breach by Spansh.
func TestRowFiltersNotFromServiceAreRefused(t *testing.T) {
	ctx := context.Background()
	c := seededClient(t)
	for name, build := range map[string]func() error{
		"stations_updated_after": func() error {
			_, _, err := c.stationSearch(ctx, search.StationQuery{ReferenceSystem: "Sol", Sort: search.SortDistance, Location: search.LocationAny, UpdatedAfter: recordsSince})
			return err
		},
		"bodies_updated_after": func() error {
			_, _, err := c.bodySearch(ctx, search.BodyQuery{ReferenceSystem: "Sol", UpdatedAfter: recordsSince})
			return err
		},
		"stars_updated_after": func() error {
			_, err := c.starSearch(ctx, search.StarQuery{ReferenceSystem: "Sol", UpdatedAfter: recordsSince})
			return err
		},
		"systems_updated_after": func() error {
			_, _, err := c.systemSearch(ctx, search.SystemQuery{ReferenceSystem: "Sol", UpdatedAfter: recordsSince})
			return err
		},
		"body_without_an_id": func() error {
			_, _, err := c.stationSearch(ctx, search.StationQuery{ReferenceSystem: "Sol", Sort: search.SortDistance, Location: search.LocationAny, BodyName: "Mercury"})
			return err
		},
		"unlisted_spectral_class": func() error {
			_, err := c.starSearch(ctx, search.StarQuery{ReferenceSystem: "Sol", SpectralClasses: []string{"m5"}})
			return err
		},
		"unlisted_luminosity_class": func() error {
			_, err := c.starSearch(ctx, search.StarQuery{ReferenceSystem: "Sol", LuminosityClasses: []string{"va"}})
			return err
		},
		"unlisted_rare_good": func() error {
			q := serviced(t, search.StationQuery{ReferenceSystem: "Sol", HomeRareGoods: true}, builderNow)
			q.RareGood = &search.RareGoodFilter{Commodity: "indi bourbon"}
			_, _, err := c.stationSearch(ctx, q)
			return err
		},
		"independent_beside_another": func() error {
			_, _, err := c.stationSearch(ctx, search.StationQuery{ReferenceSystem: "Sol", Sort: search.SortDistance, Location: search.LocationAny,
				Allegiances: []search.Allegiance{search.AllegianceEmpire, search.AllegianceIndependent}})
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := build()
			if err == nil || isContract(err) || !strings.HasPrefix(err.Error(), "spansh: ") {
				t.Errorf("error = %v, want a plain error of the adapter", err)
			}
		})
	}
}

// TestSystemRecordTime checks that a system search with a record time sends
// updated_at, cut from the clock.
func TestSystemRecordTime(t *testing.T) {
	src := recordedSource(t)
	q := search.SystemQuery{ReferenceSystem: "Sol", UpdatedAfter: recordsSince}
	if _, err := search.NewService(src, func() time.Time { return builderNow }).Systems(context.Background(), q); err != nil {
		t.Fatal(err)
	}
	req, _, err := seededClient(t).systemSearch(context.Background(), *src.gotSystem)
	if err != nil {
		t.Fatal(err)
	}
	b := marshalBuilt(t, req)
	b.onlyFilters(t, "updated_at")
	if !bytes.Contains(b.filter(t, "updated_at"), []byte("2026-12-01T00:00:00Z")) {
		t.Errorf("updated_at = %s, want it from the time asked for", b.filter(t, "updated_at"))
	}
}

// TestDecodeRowFacts checks what the new filters are verified against: a
// station's allegiance, its three outcomes told apart, and a body's type.
func TestDecodeRowFacts(t *testing.T) {
	for keys, want := range map[string]struct {
		allegiance search.Allegiance
		unknown    string
		none       bool
	}{
		`"type":"Outpost"`:                   {"", "", true},
		`"allegiance":null`:                  {"", "", true},
		`"allegiance":""`:                    {"", "", true},
		`"allegiance":"Independent"`:         {search.AllegianceIndependent, "", false},
		`"allegiance":"Frontline Solutions"`: {"", "Frontline Solutions", false},
	} {
		s := mustDecodeRow(t, `{"name":"Example Port",`+keys+`}`, selection{})
		if s.Allegiance != want.allegiance || s.UnknownAllegiance != want.unknown || s.HasNoAllegiance() != want.none {
			t.Errorf("%s decodes as %q, unknown %q, none %t; want %+v", keys, s.Allegiance, s.UnknownAllegiance, s.HasNoAllegiance(), want)
		}
	}
	for word, want := range map[string]search.BodyType{"Planet": search.BodyTypePlanet, "Star": search.BodyTypeStar, "Made Up": ""} {
		p, err := decodeBodies([]byte(`{"results":[{"name":"Example 1","type":"`+word+`"}]}`), false)
		if err != nil {
			t.Fatal(err)
		}
		if b := p.Bodies[0]; b.TypeValue != want || b.Type != word {
			t.Errorf("%q decodes as %q (%q), want %q and the word kept", word, b.TypeValue, b.Type, want)
		}
	}
}
