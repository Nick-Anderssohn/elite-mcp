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
	golden string // the subtest's name too
	// sentAt is when it was sent to Spansh, as the manifest's note gives it.
	// It is the clock its replay runs on: the window of a search with one
	// starts after the set's recorded_at, so these cases are in no list whose
	// tests run on that clock.
	sentAt time.Time
	// run asks svc the search, and returns how many rows its page holds.
	run func(ctx context.Context, svc *search.Service) (int, error)
	// rows is how many the recorded answer holds.
	rows int
}

// recordsSince is the updated_after of the recorded searches with one.
var recordsSince = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// stationsOf, bodiesOf, starsOf and systemsOf are the run of a case that asks q.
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

func systemsOf(q search.SystemQuery) func(context.Context, *search.Service) (int, error) {
	return func(ctx context.Context, svc *search.Service) (int, error) {
		p, err := svc.Systems(ctx, q)
		return len(p.Systems), err
	}
}

// sentOn26 is the given second of 10:31 UTC on 2026-12-26, the minute the
// recorded searches of rowFilterCases for stations, bodies and stars were sent
// in, and systemSentOn26 that of 10:59 UTC, the minute of those for systems.
func sentOn26(second int) time.Time { return time.Date(2026, 12, 26, 10, 31, second, 0, time.UTC) }

func systemSentOn26(second int) time.Time {
	return time.Date(2026, 12, 26, 10, 59, second, 0, time.UTC)
}

// ptr returns a pointer to v.
func ptr[T any](v T) *T { return &v }

// rowFilterCases are the recorded searches by a filter on what a row shows,
// all from Sol, with a page of 3.
var rowFilterCases = []rowFilterCase{
	{"sell_gold_above_a_price", sentOn26(5), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		Market: &search.MarketFilter{Commodity: "Gold", Side: search.SideSell, MinPrice: ptr(50000)},
	}), 3},
	{"pulse_laser_under_a_price", sentOn26(10), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50, Limit: 3,
		Modules: []search.ModuleFilter{{Name: "Pulse Laser", Class: ptr(1), Rating: "F", MaxPrice: ptr(2100)}},
	}), 3},
	{"federation_stations", sentOn26(15), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		Allegiances: []search.Allegiance{search.AllegianceFederation},
	}), 3},
	{"independent_stations", sentOn26(21), stationsOf(search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		Allegiances: []search.Allegiance{search.AllegianceIndependent},
	}), 3},
	{"star_type_updated_since", sentOn26(26), bodiesOf(search.BodyQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		BodyType: search.BodyTypeStar, UpdatedAfter: recordsSince,
	}), 3},
	{"stars_by_class", sentOn26(37), starsOf(search.StarQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		SpectralClasses: []string{"m5", "M4"}, LuminosityClasses: []string{"va", "V"},
	}), 3},
	{"one_faction", systemSentOn26(21), systemsOf(search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 60, Limit: 3,
		FactionStates: []string{"None"}, FactionGovernments: []search.Government{search.GovernmentCorporate, search.GovernmentDemocracy},
		MinFactionInfluencePercent: ptr(40.0),
	}), 3},
	{"one_of_two_factions", systemSentOn26(26), systemsOf(search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		FactionsPresent: []string{"mother gaia", "sol workers' party"}, FactionStates: []string{"None"},
		MinFactionInfluencePercent: ptr(10.0),
	}), 1},
	{"control_figures", systemSentOn26(31), systemsOf(search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 60, Limit: 3,
		PowerStates:            []search.PowerState{search.PowerStateExploited, search.PowerStateFortified},
		MinPowerControlPercent: ptr(10.0), MaxPowerControlPercent: ptr(90.0),
		MinPowerReinforcement: ptr[int64](100), MaxPowerReinforcement: ptr[int64](50000),
		MinPowerUndermining: ptr[int64](1), MaxPowerUndermining: ptr[int64](50000),
		UpdatedAfter: recordsSince,
	}), 3},
	{"named_station", systemSentOn26(36), systemsOf(search.SystemQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, Limit: 3,
		StationName: "Abraham Lincoln", StationService: search.ServiceShipyard, MaxStationArrivalLS: 1000, StationLargePadOnly: true,
	}), 1},
}

// TestRowFilterRequestsMatchGolden runs each recorded search by a filter on
// what a row shows through search.Service and the adapter, on a clock stopped
// at the time it was sent. The replay server fails the test when the request
// body differs from its golden file; the recorded answer must then decode,
// pass verification and give its rows.
func TestRowFilterRequestsMatchGolden(t *testing.T) {
	for _, c := range rowFilterCases {
		t.Run(c.golden, func(t *testing.T) {
			r := newReplayAt(t, c.sentAt)
			rows, err := c.run(context.Background(), r.svc)
			if err != nil {
				t.Fatal(err)
			}
			if rows != c.rows {
				t.Errorf("%d rows, want the %d recorded", rows, c.rows)
			}
			if n := r.srv.RequestsTo(stationSearchPath) + r.srv.RequestsTo(bodySearchPath) + r.srv.RequestsTo(systemSearchPath); n != 1 {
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
	t.Run("one_faction", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionStates: []string{"boom"},
			FactionGovernments:         []search.Government{search.GovernmentCriminal, search.GovernmentPrisonColony},
			FactionAllegiances:         []search.Allegiance{search.AllegianceIndependent, search.AllegiancePilotsFederation},
			MinFactionInfluencePercent: ptr(12.5), MaxFactionInfluencePercent: ptr(70.0)})
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[{"state":{"value":["Boom"]},
			"government":{"value":["Anarchy","Prison Colony"]},
			"allegiance":{"value":["Independent","Pilots Federation"]},
			"influence":{"comparison":"<=>","value":[0.125,0.7]}}]`)
		b.onlyFilters(t, "minor_faction_presences")
		// Each alone, an open end of the influence as 0 or 1, and a 0 as a limit.
		for want, q := range map[string]search.SystemQuery{
			`[{"government":{"value":["Theocracy"]}}]`:               {FactionGovernments: []search.Government{search.GovernmentTheocracy}},
			`[{"allegiance":{"value":["Empire"]}}]`:                  {FactionAllegiances: []search.Allegiance{search.AllegianceEmpire}},
			`[{"influence":{"comparison":"<=>","value":[0.4,1]}}]`:   {MinFactionInfluencePercent: ptr(40.0)},
			`[{"influence":{"comparison":"<=>","value":[0,0.055]}}]`: {MaxFactionInfluencePercent: ptr(5.5)},
			`[{"influence":{"comparison":"<=>","value":[0,0]}}]`:     {MaxFactionInfluencePercent: ptr(0.0)},
		} {
			q.ReferenceSystem = "Sol"
			b := buildSystem(t, q)
			sameJSON(t, b.filter(t, "minor_faction_presences"), want)
			b.onlyFilters(t, "minor_faction_presences")
		}
	})
	t.Run("a_state_of_a_named_faction", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia"},
			FactionStates: []string{"Boom"}, MinFactionInfluencePercent: ptr(20.0)})
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[{"name":{"value":["Mother Gaia"]},"state":{"value":["Boom"]},
			"influence":{"comparison":"<=>","value":[0.2,1]}},{"name":{"value":["Mother Gaia"]}}]`)
		b.onlyFilters(t, "minor_faction_presences")
	})
	t.Run("one_faction_of_two_named", func(t *testing.T) {
		// Every spelling of both stands in the first entry; a controlling
		// faction beside them is not among those that may meet it.
		q, err := search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Example Union", "Mother Gaia"},
			ControllingFaction: "Mother Gaia", FactionStates: []string{"Boom"},
			FactionSpellings: search.FactionSpellings{"Example Union": {"Example Union", "EXAMPLE UNION"}}}.Normalize()
		if err != nil {
			t.Fatal(err)
		}
		req, _, err := seededClient(t).systemSearch(context.Background(), q)
		if err != nil {
			t.Fatal(err)
		}
		b := marshalBuilt(t, req)
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[
			{"name":{"value":["Example Union","EXAMPLE UNION","Mother Gaia"]},"state":{"value":["Boom"]}},
			{"name":{"value":["Example Union","EXAMPLE UNION"]}},{"name":{"value":["Mother Gaia"]}}]`)
		sameJSON(t, b.filter(t, "controlling_minor_faction"), `{"value":["Mother Gaia"]}`)
		b = buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionsPresent: []string{"Mother Gaia"},
			ControllingFaction: "Sol Workers' Party", FactionStates: []string{"Boom"}})
		sameJSON(t, b.filter(t, "minor_faction_presences"),
			`[{"name":{"value":["Mother Gaia"]},"state":{"value":["Boom"]}},{"name":{"value":["Mother Gaia"]}}]`)
	})
	t.Run("the_controlling_faction", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", ControllingFaction: "Mother Gaia",
			FactionGovernments: []search.Government{search.GovernmentDemocracy}})
		sameJSON(t, b.filter(t, "minor_faction_presences"), `[{"name":{"value":["Mother Gaia"]},"government":{"value":["Democracy"]}}]`)
		sameJSON(t, b.filter(t, "controlling_minor_faction"), `{"value":["Mother Gaia"]}`)
		b.onlyFilters(t, "minor_faction_presences", "controlling_minor_faction")
	})
	t.Run("control_figures", func(t *testing.T) {
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol",
			MinPowerControlPercent: ptr(-2.5), MaxPowerControlPercent: ptr(150.0),
			MinPowerReinforcement: ptr[int64](1), MaxPowerReinforcement: ptr[int64](50000),
			MinPowerUndermining: ptr[int64](2), MaxPowerUndermining: ptr[int64](3)})
		sameJSON(t, b.filter(t, "power_state_control_progress"), `{"comparison":"<=>","value":[-0.025,1.5]}`)
		sameJSON(t, b.filter(t, "power_state_reinforcement"), `{"comparison":"<=>","value":[1,50000]}`)
		sameJSON(t, b.filter(t, "power_state_undermining"), `{"comparison":"<=>","value":[2,3]}`)
		b.onlyFilters(t, "power_state_control_progress", "power_state_reinforcement", "power_state_undermining")
		// An open end, and a 0 as a limit.
		b = buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol",
			MaxPowerControlPercent: ptr(25.0), MinPowerReinforcement: ptr[int64](0), MaxPowerUndermining: ptr[int64](0)})
		sameJSON(t, b.filter(t, "power_state_control_progress"), `{"comparison":"<=>","value":[-999999999,0.25]}`)
		sameJSON(t, b.filter(t, "power_state_reinforcement"), `{"comparison":"<=>","value":[0,999999999]}`)
		sameJSON(t, b.filter(t, "power_state_undermining"), `{"comparison":"<=>","value":[-999999999,0]}`)
		b = buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", MinPowerControlPercent: ptr(25.0)})
		sameJSON(t, b.filter(t, "power_state_control_progress"), `{"comparison":"<=>","value":[0.25,999999999]}`)
		b.onlyFilters(t, "power_state_control_progress")
	})
	t.Run("one_station", func(t *testing.T) {
		// All of it in one entry, beside the types a search for a service
		// alone asks for.
		var alone []struct{ Type json.RawMessage }
		b := buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", StationService: search.ServiceShipyard})
		if err := json.Unmarshal(b.filter(t, "stations"), &alone); err != nil || len(alone) != 1 {
			t.Fatalf("%d entries, %v; want one", len(alone), err)
		}
		types := string(alone[0].Type)
		sameJSON(t, b.filter(t, "stations"), `[{"type":`+types+`,"services":{"value":["Shipyard"]}}]`)
		b = buildSystem(t, search.SystemQuery{ReferenceSystem: "Sol", StationName: "Abraham Lincoln",
			StationService: search.ServiceShipyard, MaxStationArrivalLS: 1000, StationLargePadOnly: true})
		sameJSON(t, b.filter(t, "stations"), `[{"type":`+types+`,"name":{"value":["Abraham Lincoln"]},"services":{"value":["Shipyard"]},
			"distance_to_arrival":{"comparison":"<=>","value":[0,1000]},"large_pads":{"comparison":"<=>","value":[1,1000000]}}]`)
		b.onlyFilters(t, "stations")
		// Each alone.
		for want, q := range map[string]search.SystemQuery{
			`"name":{"value":["Abraham Lincoln"]}`:                            {StationName: "Abraham Lincoln"},
			`"distance_to_arrival":{"comparison":"<=>","value":[0,50.5]}`:     {MaxStationArrivalLS: 50.5},
			`"large_pads":{"comparison":"<=>","value":[1,1000000]}`:           {StationLargePadOnly: true},
			`"name":{"value":["Example Port","EXAMPLE PORT","example port"]}`: {},
		} {
			q.ReferenceSystem = "Sol"
			if q.AsksAboutStation() {
				q = servicedSystem(t, q)
			} else {
				// Every spelling, and the order, as the service resolves them.
				q.Sort = systemOrder(search.SystemOrderDistance, search.SortAscending)
				q.StationName, q.StationSpellings = "Example Port", []string{"Example Port", "EXAMPLE PORT", "example port"}
			}
			req, _, err := seededClient(t).systemSearch(context.Background(), q)
			if err != nil {
				t.Fatal(err)
			}
			sameJSON(t, marshalBuilt(t, req).filter(t, "stations"), `[{"type":`+types+`,`+want+`}]`)
		}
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
	systems := func(q search.SystemQuery, now time.Time, answer string) func(*testing.T) outcome {
		return func(t *testing.T) outcome {
			q.ReferenceSystem = "Sol"
			// The recorded lookups give a faction's name in Spansh's spelling.
			src := lookupSource{querySource: recordedSource(t), client: newReplay(t).client}
			if _, err := search.NewService(src, func() time.Time { return now }).Systems(ctx, q); err != nil {
				t.Fatal(err)
			}
			req, _, err := seededClient(t).systemSearch(ctx, *src.gotSystem)
			if err != nil {
				t.Fatal(err)
			}
			p, err := ignoringReplay(t, now, systemSearchPath, req, answer).svc.Systems(ctx, q)
			return outcome{len(p.Systems), err}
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
		// The first row has an independent faction, and one above 50 percent
		// that is not it.
		{"faction", systems(search.SystemQuery{FactionAllegiances: []search.Allegiance{search.AllegianceIndependent}, MinFactionInfluencePercent: ptr(50.0)},
			systemSentOn26(21), "system_search/one_faction.json"), "no faction has an allegiance of [independent] and has an influence of at least 50 percent"},
		// Others in Sol are in the state, and the one named is not.
		{"state_of_a_named_faction", systems(search.SystemQuery{FactionsPresent: []string{"mother gaia"}, FactionStates: []string{"Expansion"}},
			systemSentOn26(26), "system_search/faction_present.json"), `no faction named "Mother Gaia" is in any of the states ["Expansion"]`},
		{"control_figure", systems(search.SystemQuery{MaxPowerUndermining: ptr[int64](0)},
			systemSentOn26(31), "system_search/control_figures.json"), "Power undermining 2041, and at most 0 was asked for"},
		{"station_of_a_system", systems(search.SystemQuery{StationName: "Abraham Lincoln", MaxStationArrivalLS: 100},
			systemSentOn26(36), "system_search/named_station.json"), `is named "Abraham Lincoln" and is at most 100 ls from the arrival star`},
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
// allegiances, the body types, or a faction's governments or allegiances that
// Spansh's list no longer holds stops the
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
		{"faction_government", fieldFactionGovernment, "Anarchy", string(search.GovernmentCriminal), func(t *testing.T, c *Client) error {
			_, _, err := c.systemSearch(ctx, servicedSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionGovernments: []search.Government{search.GovernmentCriminal}}))
			return err
		}},
		{"faction_allegiance", fieldFactionAllegiance, "Independent", string(search.AllegianceIndependent), func(t *testing.T, c *Client) error {
			_, _, err := c.systemSearch(ctx, servicedSystem(t, search.SystemQuery{ReferenceSystem: "Sol", FactionAllegiances: []search.Allegiance{search.AllegianceIndependent}}))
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
