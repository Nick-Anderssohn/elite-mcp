package spansh

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path"
	"reflect"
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
	kindStations    = "stations"
	kindFieldValues = "field_values"
	kindSystems     = "systems"
	kindErrors      = "errors"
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
	{"InterstellarFactors", "interstellar_factors", interstellarFactorsQuery()},
	{"TwoServices", "two_services", search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 50,
		Services: []search.StationService{search.ServiceInterstellarFactors, search.ServiceBlackMarket},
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
}

func rawTraderQuery(page int) search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 200,
		MaterialTraders: []search.MaterialTrader{search.TraderRaw},
		LargePadOnly:    true, MaxArrivalLS: 5000, Limit: 3, Page: page,
	}
}

func interstellarFactorsQuery() search.StationQuery {
	return search.StationQuery{
		ReferenceSystem: "Sol", MaxDistanceLY: 15,
		Services: []search.StationService{search.ServiceInterstellarFactors}, Limit: 3,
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

// recordedList returns the recorded value list for a field.
func recordedList(t testing.TB, field listField) []string {
	t.Helper()
	list, err := decodeValueList(readFile(t, "responses/field_values/"+field.name+".json"), field.named)
	if err != nil {
		t.Fatal(err)
	}
	return list
}

// seededClient is a Client whose value lists are already the recorded ones,
// so building a request makes no call. Its HTTP client points nowhere.
func seededClient(t testing.TB) *Client {
	t.Helper()
	c := New(upstream.New(upstream.Options{Clock: instantClock{}}), "http://127.0.0.1:1")
	for _, f := range []listField{fieldType, fieldServices, fieldMaterialTrader, fieldTechnologyBroker} {
		list := recordedList(t, f)
		if _, err := c.lists.get(context.Background(), f.name, func(context.Context) ([]string, error) {
			return list, nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	return c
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
