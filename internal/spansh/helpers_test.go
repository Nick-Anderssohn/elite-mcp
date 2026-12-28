package spansh

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/upstream"
)

// replayDir is the set of recorded Spansh files every replay test serves.
// Its manifest says how each file was recorded and which were edited.
const replayDir = "testdata/replay"

// The kinds of recorded answer, each in its own folder under responses/. A
// fuzz target takes every file of its kind as a seed.
const (
	kindStations          = "stations"
	kindFieldValues       = "field_values"  // the station value lists
	kindStationNames      = "station_names" // the station name lookups
	kindBodies            = "bodies"
	kindBodyFieldValues   = "body_field_values"
	kindBodyNames         = "body_names"    // the body name lookups
	kindSystemLookup      = "system_lookup" // the system name lookups
	kindSystemSearch      = "system_search"
	kindSystemFieldValues = "system_field_values"
	kindFactionNames      = "faction_names"   // the minor faction name lookups
	kindSortableFields    = "sortable_fields" // the lists of fields a search can be sorted by
	kindRouteStarts       = "route_starts"
	kindRoutePlots        = "route_plots" // the answers to a question after a plot
	kindErrors            = "errors"
)

// instantClock is an upstream.Clock that never waits, so no test waits on
// pacing or on the retry delay.
type instantClock struct{}

func (instantClock) Now() time.Time { return time.Now() }

func (instantClock) Sleep(ctx context.Context, _ time.Duration) error { return ctx.Err() }

// replay is a Spansh adapter and a search service in front of a replay
// server serving the recorded set.
type replay struct {
	srv    *spanshtest.Server
	client *Client
	svc    *search.Service
}

func newReplay(t *testing.T) replay {
	t.Helper()
	srv := spanshtest.New(t, os.DirFS(replayDir), spanshtest.Options{})
	http := upstream.New(upstream.Options{UserAgent: "elite-mcp-test", Clock: instantClock{}})
	client := New(http, srv.URL()+"/")
	return replay{srv: srv, client: client, svc: search.NewService(client, srv.RecordedAt)}
}

// answerGet replaces the answers to GET requests for path and query.
func (r replay) answerGet(t *testing.T, path, query string, answers ...spanshtest.Answer) {
	t.Helper()
	r.srv.Handle(spanshtest.Route{Method: "GET", Path: path, Query: query, Answers: answers})
}

// answerSearch replaces the answers to the station search whose golden body
// is requests/stations/<golden>.json.
func (r replay) answerSearch(t *testing.T, golden string, answers ...spanshtest.Answer) {
	t.Helper()
	r.srv.Handle(spanshtest.Route{
		Method:  "POST",
		Path:    stationSearchPath,
		Body:    "requests/stations/" + golden + ".json",
		Answers: answers,
	})
}

// answerBodySearch replaces the answers to the body search whose golden
// body is requests/bodies/<golden>.json.
func (r replay) answerBodySearch(t *testing.T, golden string, answers ...spanshtest.Answer) {
	t.Helper()
	r.srv.Handle(spanshtest.Route{
		Method:  "POST",
		Path:    bodySearchPath,
		Body:    "requests/bodies/" + golden + ".json",
		Answers: answers,
	})
}

// answerSystemSearch replaces the answers to the system search whose golden
// body is requests/systems/<golden>.json.
func (r replay) answerSystemSearch(t *testing.T, golden string, answers ...spanshtest.Answer) {
	t.Helper()
	r.srv.Handle(spanshtest.Route{
		Method:  "POST",
		Path:    systemSearchPath,
		Body:    "requests/systems/" + golden + ".json",
		Answers: answers,
	})
}

// file is an answer with the given status and the recorded file
// responses/<name>.
func file(status int, name string) spanshtest.Answer {
	return spanshtest.Answer{Status: status, File: "responses/" + name}
}

// stationCase is one station search of the golden set. The live tests run
// the same queries against the real Spansh.
type stationCase struct {
	name   string // the subtest's name
	golden string // the golden body and answer: requests/stations/<golden>.json
	query  search.StationQuery
}

// stationCases are the searches of acceptance criterion 11.
var stationCases = []stationCase{
	{"RawTraderLargePadArrivalAndDistance", "raw_trader", rawTraderQuery(0)},
	{"GuardianBroker", "guardian_broker", search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 200,
		TechBrokers: []search.TechBroker{search.BrokerGuardian}, Limit: 3,
	}},
	{"Repair", "repair", repairQuery()},
	{"TwoServices", "two_services", search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50,
		Services: []search.StationService{search.ServiceRepair, search.ServiceBlackMarket},
		Limit:    3,
	}},
	{"OrbitalWithArrivalLimit", "orbital_arrival", search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 20, MaxArrivalLS: 1000,
		Location: search.LocationOrbital, Limit: 3,
	}},
	{"Page1", "raw_trader_page_1", rawTraderQuery(1)},
	{"FleetCarriersIncluded", "fleet_carriers", search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 15, IncludeFleetCarriers: true, Limit: 3,
	}},
	// Appended last: other tests take a case by its place in the list.
	{"RecordCleaner", "record_cleaner", recordCleanerQuery()},
	{"ControlledByFaction", "controlled_by_faction", controlledByFactionQuery()},
	{"ProhibitedNarcotics", "prohibited_narcotics", prohibitedNarcoticsQuery()},
}

// prohibitedNarcoticsQuery is a search for the stations within 30 ly of Sol
// that Spansh lists as prohibiting Narcotics, with a page of 3. It is the one
// case of the golden set that reads the prohibited goods.
func prohibitedNarcoticsQuery() search.StationQuery {
	return search.StationQuery{ReferenceSystem: "Sol", MaxDistanceLY: 30, ProhibitedCommodity: "Narcotics", Limit: 3}
}

// stationMarketCase is one station market search of the golden set: the
// market of one station named by its name, of the stations of Sol, through
// search.Service.StationMarket. The live test asks the same of the real
// Spansh.
type stationMarketCase struct {
	name   string // the subtest's name
	golden string // the golden body and answer: requests/stations/<golden>.json
	query  search.StationMarketQuery
}

// stationMarketCases are the two recorded station market searches. Each
// station is in Sol, which cannot be colonised, so its name is the game's
// own; neither switch is set.
var stationMarketCases = []stationMarketCase{
	{"Daedalus", "station_market_daedalus", search.StationMarketQuery{ReferenceSystem: "Sol", StationName: "Daedalus"}},
	{"AbrahamLincoln", "station_market_abraham_lincoln", search.StationMarketQuery{ReferenceSystem: "Sol", StationName: "Abraham Lincoln"}},
}

// controlledByFactionQuery is a search for the stations of Sol that the
// minor faction Mother Gaia controls, with a page of 3. Sol cannot be
// colonised, so every station of its answer has the game's own name.
func controlledByFactionQuery() search.StationQuery {
	return search.StationQuery{ReferenceSystem: "Sol", ReferenceSystemOnly: true, ControllingFaction: "mother gaia", Limit: 3}
}

func rawTraderQuery(page int) search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 200,
		MaterialTraders: []search.MaterialTrader{search.TraderRaw},
		LargePadOnly:    true, MaxArrivalLS: 5000, Limit: 3, Page: page,
	}
}

// repairQuery is a search for a service every row of its recorded answer
// offers: repair within 15 ly of Sol, with a page of 3.
func repairQuery() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 15,
		Services: []search.StationService{search.ServiceRepair}, Limit: 3,
	}
}

// recordCleanerQuery is a search for the Record Cleaner within 100 ly of
// Sol, with a page of 3. No station of Sol offers one, so it also stands for
// a search whose service the unfiltered rows around Sol lack.
func recordCleanerQuery() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 100,
		Services: []search.StationService{search.ServiceRecordCleaner}, Limit: 3,
	}
}

// readFile reads a file of the recorded set.
func readFile(t testing.TB, name string) []byte {
	t.Helper()
	data, err := os.ReadFile(path.Join(replayDir, name))
	if err != nil {
		t.Fatal(err)
	}
	return data
}

// listKinds is the folder under responses/ that holds the recorded value
// lists of each kind of search, by the path of its lists.
var listKinds = map[string]string{
	stationFieldValuesPath: kindFieldValues,
	bodyFieldValuesPath:    kindBodyFieldValues,
	systemFieldValuesPath:  kindSystemFieldValues,
}

// listFile is the recorded value list a field is read from, within the set:
// responses/<kind>/<field>.json.
func listFile(t testing.TB, field listField) string {
	t.Helper()
	kind, ok := listKinds[field.dir]
	if !ok {
		t.Fatalf("no folder of recorded lists for %s", field.dir)
	}
	return path.Join("responses", kind, field.name+".json")
}

// recordedList returns the recorded value list for a field.
func recordedList(t testing.TB, field listField) []string {
	t.Helper()
	list, err := decodeValueList(readFile(t, listFile(t, field)), field)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// seededClient is a Client whose value lists and lists of sortable fields are
// already the recorded ones, so building a request makes no call. Its HTTP client points nowhere.
func seededClient(t testing.TB) *Client {
	t.Helper()
	return seededClientEditing(t, nil)
}

// seededClientEditing is seededClient with the recorded lists of each path
// first handed to edit, when it is not nil, so that a test can hold a list as
// if Spansh had answered otherwise.
func seededClientEditing(t testing.TB, edit func(map[listField][]string)) *Client {
	t.Helper()
	c := New(upstream.New(upstream.Options{Clock: instantClock{}}), "http://127.0.0.1:1")
	for _, f := range listFields {
		lists, err := decodeValueLists(readFile(t, listFile(t, f)), fieldsAt(f.path()))
		if err != nil {
			t.Fatal(err)
		}
		if edit != nil {
			edit(lists)
		}
		if _, err := c.lists.get(context.Background(), f.path(), func(context.Context) (map[listField][]string, error) {
			return lists, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range sortedKinds() {
		if _, err := c.sortables.get(context.Background(), kind.list.path, func(context.Context) ([]string, error) {
			return recordedSortableFields(t, kind.list), nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

// builderNow is the clock the request-building tests run on: the recording
// time of the replay set.
var builderNow = time.Date(2026, 12, 4, 23, 25, 0, 0, time.UTC)

// querySource is a search.Source that answers each open vocabulary from its
// recorded list, resolves every system, station and faction name to itself,
// and keeps the query the service hands to Stations, Bodies, Systems or
// Stars, answering it with no rows.
type querySource struct {
	names     map[search.OpenVocabulary][]string
	got       *search.StationQuery
	gotBody   *search.BodyQuery
	gotSystem *search.SystemQuery
	gotStar   *search.StarQuery
}

// namedBodyID is the id querySource gives any body: that of Mercury, which is
// above 2^53, so that an id read as a float would show.
const namedBodyID = 36028807496337771

func (s *querySource) FindSystems(_ context.Context, name string) ([]search.System, error) {
	return []search.System{{Name: strings.TrimSpace(name)}}, nil
}

// FindStationNames offers name as the one station like it, so a station name
// resolves to itself.
func (s *querySource) FindStationNames(_ context.Context, name string) ([]string, error) {
	return []string{strings.TrimSpace(name)}, nil
}

// FindFactionNames offers name as the one faction like it, so a faction's
// name resolves to itself.
func (s *querySource) FindFactionNames(_ context.Context, name string) ([]string, error) {
	return []string{strings.TrimSpace(name)}, nil
}

// FindBodies offers name as the one body like it, with namedBodyID, so a
// body's name resolves to itself.
func (s *querySource) FindBodies(_ context.Context, name string) ([]search.NamedBody, error) {
	return []search.NamedBody{{ID: namedBodyID, Name: strings.TrimSpace(name)}}, nil
}

func (s *querySource) Names(_ context.Context, v search.OpenVocabulary) ([]string, error) {
	return slices.Clone(s.names[v]), nil
}

func (s *querySource) Stations(_ context.Context, q search.StationQuery) (search.StationPage, error) {
	s.got = &q
	return search.StationPage{}, nil
}

func (s *querySource) Bodies(_ context.Context, q search.BodyQuery) (search.BodyPage, error) {
	s.gotBody = &q
	return search.BodyPage{}, nil
}

func (s *querySource) Systems(_ context.Context, q search.SystemQuery) (search.SystemPage, error) {
	s.gotSystem = &q
	return search.SystemPage{}, nil
}

func (s *querySource) Stars(_ context.Context, q search.StarQuery) (search.StarPage, error) {
	s.gotStar = &q
	return search.StarPage{}, nil
}

// StartRoute takes no route: no test plots one through a querySource.
func (s *querySource) StartRoute(context.Context, search.RouteRequest) (string, error) {
	return "", &search.RouteStartError{Problem: search.StartNeverLeft}
}

// RoutePlot knows no plot.
func (s *querySource) RoutePlot(context.Context, string) (search.RoutePlot, error) {
	return search.RoutePlot{State: search.PlotNotKnown}, nil
}

// recordedSource is a querySource whose names are the recorded lists.
func recordedSource(t testing.TB) *querySource {
	t.Helper()
	names := map[search.OpenVocabulary][]string{}
	for v, field := range vocabFields {
		names[v] = recordedList(t, field)
		if without, ok := vocabWithout[v]; ok {
			others := recordedList(t, without)
			names[v] = slices.DeleteFunc(names[v], func(name string) bool { return slices.Contains(others, name) })
		}
	}
	return &querySource{names: names}
}

// serviced returns q as search.Service hands it to a source on a clock
// stopped at now: normalised, with its open names in Spansh's spelling and,
// when it has a market part, ships or modules, its freshness window. Only
// the service can set the window, so this is how a test gets such a query a
// source accepts.
func serviced(t testing.TB, q search.StationQuery, now time.Time) search.StationQuery {
	t.Helper()
	src := recordedSource(t)
	svc := search.NewService(src, func() time.Time { return now })
	if _, err := svc.Stations(context.Background(), q); err != nil {
		t.Fatalf("Service.Stations: %v", err)
	}
	if src.got == nil {
		t.Fatal("no search reached the source")
	}
	return *src.got
}

// servicedWholeMarket returns the station query search.Service.StationMarket
// hands to a source for q: one row, nearest first, asking for the whole
// market. Only the service can set that switch, so this is how a test gets
// such a query. The source answers with no row, so the service's error is
// not looked at.
func servicedWholeMarket(t testing.TB, q search.StationMarketQuery) search.StationQuery {
	t.Helper()
	src := recordedSource(t)
	_, _ = search.NewService(src, nil).StationMarket(context.Background(), q)
	if src.got == nil {
		t.Fatal("no search reached the source")
	}
	return *src.got
}

// selected returns the selection of q, a query as search.Service hands it to a
// source.
func selected(t testing.TB, q search.StationQuery) selection {
	t.Helper()
	sel, err := selectionOf(q)
	if err != nil {
		t.Fatalf("selectionOf: %v", err)
	}
	return sel
}

// servicedBody returns q as search.Service hands it to a source: normalised,
// with its open names in Spansh's spelling.
func servicedBody(t testing.TB, q search.BodyQuery) search.BodyQuery {
	t.Helper()
	src := recordedSource(t)
	if _, err := search.NewService(src, nil).Bodies(context.Background(), q); err != nil {
		t.Fatalf("Service.Bodies: %v", err)
	}
	if src.gotBody == nil {
		t.Fatal("no search reached the source")
	}
	return *src.gotBody
}

// servicedSystem returns q as search.Service hands it to a source:
// normalised, with its faction states and Powers in Spansh's spelling.
func servicedSystem(t testing.TB, q search.SystemQuery) search.SystemQuery {
	t.Helper()
	src := recordedSource(t)
	if _, err := search.NewService(src, nil).Systems(context.Background(), q); err != nil {
		t.Fatalf("Service.Systems: %v", err)
	}
	if src.gotSystem == nil {
		t.Fatal("no search reached the source")
	}
	return *src.gotSystem
}

// servicedStar returns q as search.Service hands it to a source: normalised,
// with its reference system resolved.
func servicedStar(t testing.TB, q search.StarQuery) search.StarQuery {
	t.Helper()
	src := recordedSource(t)
	if _, err := search.NewService(src, nil).Stars(context.Background(), q); err != nil {
		t.Fatalf("Service.Stars: %v", err)
	}
	if src.gotStar == nil {
		t.Fatal("no search reached the source")
	}
	return *src.gotStar
}

// sameJSON fails the test unless got and want are the same JSON value, with
// numbers compared as written.
func sameJSON(t *testing.T, got []byte, want string) {
	t.Helper()
	g, err := decodeAny(got)
	if err != nil {
		t.Fatalf("got %s: %v", got, err)
	}
	w, err := decodeAny([]byte(want))
	if err != nil {
		t.Fatalf("want %s: %v", want, err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Errorf("JSON differs\n got:  %s\n want: %s", got, want)
	}
}

func decodeAny(data []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()
	var v any
	err := dec.Decode(&v)
	return v, err
}

// asContract returns err as a *search.SourceContractError, or fails the test.
func asContract(t *testing.T, err error) *search.SourceContractError {
	t.Helper()
	var ce *search.SourceContractError
	if !errors.As(err, &ce) {
		t.Fatalf("error = %v (%T), want a *search.SourceContractError", err, err)
	}
	return ce
}

// isContract reports whether err is, or wraps, a *search.SourceContractError.
// A check that an error is not a contract error uses it, not a type
// assertion, so that it still sees a *search.SourceValueMissingError, which
// wraps one.
func isContract(err error) bool {
	var ce *search.SourceContractError
	return errors.As(err, &ce)
}

// asUnavailable returns err as a *search.SourceUnavailableError, or fails the
// test.
func asUnavailable(t *testing.T, err error) *search.SourceUnavailableError {
	t.Helper()
	var ue *search.SourceUnavailableError
	if !errors.As(err, &ue) {
		t.Fatalf("error = %v (%T), want a *search.SourceUnavailableError", err, err)
	}
	return ue
}

// wantDetail fails the test unless the contract error's detail holds part.
func wantDetail(t *testing.T, ce *search.SourceContractError, part string) {
	t.Helper()
	if !strings.Contains(ce.Detail, part) {
		t.Errorf("detail = %q, want it to mention %q", ce.Detail, part)
	}
}

// names returns the names of systems.
func names(systems []search.System) []string {
	out := make([]string, len(systems))
	for i, s := range systems {
		out[i] = s.Name
	}
	return out
}
