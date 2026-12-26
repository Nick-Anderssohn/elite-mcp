package statetools_test

import (
	"context"
	"log/slog"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/statetools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// fakeTracker answers each question with its view (view for Status), or
// err. It needs no source: the tools see only views. The two questions that
// name a ship by its id answer with shipLoadout and shipInputs, whatever the
// id, and record it in ids. Exobiology answers with exobiology, whatever the
// query, and records the query in queries; FactionReputation does the same
// with factions and factionQueries.
type fakeTracker struct {
	mu          sync.Mutex
	view        commander.StatusView
	loadout     commander.LoadoutView
	shipLoadout commander.LoadoutView
	shipInputs  commander.EngineeringInputsView
	route       commander.RouteView
	materials   commander.MaterialsView
	cargo       commander.CargoView
	engineers   commander.EngineersView
	inputs      commander.EngineeringInputsView
	ranks       commander.RanksView
	missions    commander.MissionsView
	vouchers    commander.VouchersView
	fines       commander.FinesAndBountiesView
	ships       commander.StoredShipsView
	modules     commander.StoredModulesView
	pledge      commander.PledgeView
	politics    commander.PoliticsView
	signals     commander.SignalsView
	trades      commander.TradesView
	market      commander.MarketView
	exobiology  commander.ExobiologyView
	statistics  commander.StatisticsView
	factions    commander.FactionReputationView
	err         error
	calls       int
	// asked names each question asked, in order.
	asked []string
	// ids are the ids the questions that name a ship were asked, in order.
	ids []commander.ShipID
	// queries are the queries Exobiology was asked, in order.
	queries []commander.ExobiologyQuery
	// factionQueries are the queries FactionReputation was asked, in order.
	factionQueries []commander.FactionReputationQuery
}

func (f *fakeTracker) Status(context.Context) (commander.StatusView, error) {
	return answer(f, "status", f.view)
}

func (f *fakeTracker) Loadout(context.Context) (commander.LoadoutView, error) {
	return answer(f, "loadout", f.loadout)
}

func (f *fakeTracker) LoadoutOfShip(_ context.Context, id commander.ShipID) (commander.LoadoutView, error) {
	f.recordID(id)
	return answer(f, "loadout_of_ship", f.shipLoadout)
}

func (f *fakeTracker) EngineeringInputsOfShip(_ context.Context, id commander.ShipID) (commander.EngineeringInputsView, error) {
	f.recordID(id)
	return answer(f, "engineering_inputs_of_ship", f.shipInputs)
}

// recordID records the id a question that names a ship was asked.
func (f *fakeTracker) recordID(id commander.ShipID) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ids = append(f.ids, id)
}

func (f *fakeTracker) Route(context.Context) (commander.RouteView, error) {
	return answer(f, "route", f.route)
}

func (f *fakeTracker) Materials(context.Context) (commander.MaterialsView, error) {
	return answer(f, "materials", f.materials)
}

func (f *fakeTracker) Cargo(context.Context) (commander.CargoView, error) {
	return answer(f, "cargo", f.cargo)
}

func (f *fakeTracker) Engineers(context.Context) (commander.EngineersView, error) {
	return answer(f, "engineers", f.engineers)
}

func (f *fakeTracker) EngineeringInputs(context.Context) (commander.EngineeringInputsView, error) {
	return answer(f, "engineering_inputs", f.inputs)
}

func (f *fakeTracker) Ranks(context.Context) (commander.RanksView, error) {
	return answer(f, "ranks", f.ranks)
}

func (f *fakeTracker) Missions(context.Context) (commander.MissionsView, error) {
	return answer(f, "missions", f.missions)
}

func (f *fakeTracker) Vouchers(context.Context) (commander.VouchersView, error) {
	return answer(f, "vouchers", f.vouchers)
}

func (f *fakeTracker) FinesAndBounties(context.Context) (commander.FinesAndBountiesView, error) {
	return answer(f, "fines_and_bounties", f.fines)
}

func (f *fakeTracker) StoredShips(context.Context) (commander.StoredShipsView, error) {
	return answer(f, "stored_ships", f.ships)
}

func (f *fakeTracker) StoredModules(context.Context) (commander.StoredModulesView, error) {
	return answer(f, "stored_modules", f.modules)
}

func (f *fakeTracker) Pledge(context.Context) (commander.PledgeView, error) {
	return answer(f, "pledge", f.pledge)
}

func (f *fakeTracker) Politics(context.Context) (commander.PoliticsView, error) {
	return answer(f, "politics", f.politics)
}

func (f *fakeTracker) Signals(context.Context) (commander.SignalsView, error) {
	return answer(f, "signals", f.signals)
}

func (f *fakeTracker) Trades(context.Context) (commander.TradesView, error) {
	return answer(f, "trades", f.trades)
}

func (f *fakeTracker) Market(context.Context) (commander.MarketView, error) {
	return answer(f, "market", f.market)
}

func (f *fakeTracker) Exobiology(_ context.Context, q commander.ExobiologyQuery) (commander.ExobiologyView, error) {
	f.mu.Lock()
	f.queries = append(f.queries, q)
	f.mu.Unlock()
	return answer(f, "exobiology", f.exobiology)
}

func (f *fakeTracker) Statistics(context.Context) (commander.StatisticsView, error) {
	return answer(f, "statistics", f.statistics)
}

func (f *fakeTracker) FactionReputation(_ context.Context, q commander.FactionReputationQuery) (commander.FactionReputationView, error) {
	f.mu.Lock()
	f.factionQueries = append(f.factionQueries, q)
	f.mu.Unlock()
	return answer(f, "faction_reputation", f.factions)
}

// answer counts the question named question to f and gives v, or f's
// error.
func answer[V any](f *fakeTracker, question string, v V) (V, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	f.asked = append(f.asked, question)
	if f.err != nil {
		var zero V
		return zero, f.err
	}
	return v, nil
}

// journalDirFlag is the flag name the tests register the tools with, as
// config exports it: without its dashes.
const journalDirFlag = "journal-dir"

// commanderStatus is the tool's name, as a client calls it.
const commanderStatus = "commander_status"

// fixedNow is the clock of every view the tests build: the time the view
// was taken.
var fixedNow = time.Date(3311, time.March, 14, 12, 0, 0, 0, time.UTC)

// connect registers the state tools over tr on a protected server, as the
// app does, and returns a client session on the newest path and the log.
func connect(t *testing.T, tr statetools.Tracker) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	return connectWithFlag(t, tr, journalDirFlag)
}

// connectWithFlag is connect with the journal folder flag named flag.
func connectWithFlag(t *testing.T, tr statetools.Tracker, flag string) (*mcp.ClientSession, *mcptest.LogBuffer) {
	t.Helper()
	logs := &mcptest.LogBuffer{}
	s := mcp.NewServer(&mcp.Implementation{Name: "statetools-test", Version: "v0.0.0"}, &mcp.ServerOptions{
		Capabilities: &mcp.ServerCapabilities{Tools: &mcp.ToolCapabilities{}},
	})
	toolkit.Protect(s, toolkit.Options{Logger: slog.New(slog.NewJSONHandler(logs, &slog.HandlerOptions{Level: slog.LevelDebug}))})
	if err := statetools.Register(s, tr, flag); err != nil {
		t.Fatalf("Register: %v", err)
	}
	return mcptest.Connect(t, s, mcptest.Newest), logs
}

// callStatus calls commander_status with no arguments and fails the test on
// a protocol error.
func callStatus(t *testing.T, cs *mcp.ClientSession) *mcp.CallToolResult {
	t.Helper()
	return callWith(t, cs, map[string]any{})
}

// callWith calls commander_status with args and fails the test on a
// protocol error.
func callWith(t *testing.T, cs *mcp.ClientSession, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: commanderStatus, Arguments: args})
	if err != nil {
		t.Fatalf("CallTool is a protocol error, want a result: %v", err)
	}
	return res
}

// answerOf returns commander_status's answer to view, as text and decoded.
func answerOf(t *testing.T, view commander.StatusView) (string, map[string]any) {
	t.Helper()
	cs, _ := connect(t, &fakeTracker{view: view})
	return mcptest.Answer(t, callStatus(t, cs))
}

// listedStatusTool returns commander_status as a client sees it.
func listedStatusTool(t *testing.T, cs *mcp.ClientSession) *mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range res.Tools {
		if tool.Name == commanderStatus {
			return tool
		}
	}
	t.Fatalf("%s is not listed", commanderStatus)
	return nil
}

// The made-up times of a known view.
var (
	asOf      = fixedNow.Add(-90 * time.Second)
	seenAt    = fixedNow.Add(-2 * time.Hour)
	creditsAt = fixedNow.Add(-3 * time.Hour)
	legalAt   = fixedNow.Add(-1 * time.Minute)
)

// knownView is a view in which every part is known, with made-up values:
// docked at a station, the game open, no warning.
func knownView() commander.StatusView {
	return commander.StatusView{
		Meta: commander.Meta{
			AsOf:    asOf,
			TakenAt: fixedNow,
			Game:    commander.GameIsOpen,
			Counts:  commander.ReadCounts{Lines: 40, Dropped: 0, FilesWalked: 1},
		},
		Commander: "Test Pilot",
		Place: commander.Place{
			Known:       commander.KnownYes,
			System:      "Sol",
			SeenAt:      seenAt,
			Body:        "Earth",
			Station:     "Abraham Lincoln",
			StationType: "Orbis",
			Docked:      true,
		},
		Ship: commander.ShipIdentity{
			Known:    commander.KnownYes,
			TypeCode: "cobramkiii",
			TypeName: "Cobra Mk III",
			ID:       commander.Some(commander.ShipID(7)),
			Name:     commander.Some("Example Wanderer"),
			Ident:    commander.Some("EX-01"),
		},
		Credits:    commander.Credits{Known: commander.KnownYes, Amount: 1234567, At: creditsAt},
		LegalState: commander.LegalState{Known: commander.KnownYes, Value: "Clean", At: legalAt},
	}
}

// unknownView is a view in which nothing is known, for the reason k: no
// login was held. The legal state is not written yet, as commander says of
// a status file that holds none.
func unknownView(k commander.Known) commander.StatusView {
	return commander.StatusView{
		Meta:       commander.Meta{TakenAt: fixedNow, Game: commander.GameIsStarting},
		Place:      commander.Place{Known: k},
		Ship:       commander.ShipIdentity{Known: k},
		Credits:    commander.Credits{Known: k},
		LegalState: commander.LegalState{Known: commander.NotWrittenYet},
	}
}

// notKnownParts returns the part of each entry of an answer's not_known, in
// order, failing the test when not_known is not a list.
func notKnownParts(t *testing.T, got map[string]any) []string {
	t.Helper()
	var parts []string
	for _, e := range notKnownEntries(t, got) {
		parts = append(parts, e["part"].(string))
	}
	return parts
}

// notKnownEntries returns an answer's not_known, failing the test when it
// is not a list of objects.
func notKnownEntries(t *testing.T, got map[string]any) []map[string]any {
	t.Helper()
	list, ok := got["not_known"].([]any)
	if !ok {
		t.Fatalf("not_known is %T, want a list: %v", got["not_known"], got["not_known"])
	}
	out := make([]map[string]any, len(list))
	for i, e := range list {
		m, ok := e.(map[string]any)
		if !ok {
			t.Fatalf("not_known[%d] is %T, want an object", i, e)
		}
		out[i] = m
	}
	return out
}

// notKnownEntry returns the entry of not_known for part, failing the test
// when there is none.
func notKnownEntry(t *testing.T, got map[string]any, part string) map[string]any {
	t.Helper()
	for _, e := range notKnownEntries(t, got) {
		if e["part"] == part {
			return e
		}
	}
	t.Fatalf("not_known names no %q: %v", part, got["not_known"])
	return nil
}

// warningsOf returns an answer's warnings, failing the test when they are
// not a list of strings.
func warningsOf(t *testing.T, got map[string]any) []string {
	t.Helper()
	list, ok := got["warnings"].([]any)
	if !ok {
		t.Fatalf("warnings is %T, want a list: %v", got["warnings"], got["warnings"])
	}
	out := make([]string, len(list))
	for i, w := range list {
		s, ok := w.(string)
		if !ok {
			t.Fatalf("warnings[%d] is %T, want a string", i, w)
		}
		out[i] = s
	}
	return out
}

// envelopeKeys are the properties every state answer holds, as and when
// the envelope's rules say.
var envelopeKeys = []string{"as_of", "age_seconds", "game_state", "login_in_progress", "not_known", "warnings", "data_source"}
