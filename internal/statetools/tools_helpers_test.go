package statetools_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// What the tests of ship_loadout and plotted_route share: the tools' names,
// a call by name, and the made-up views the tools are given.

// The names of the two tools, as a client calls them.
const (
	shipLoadout  = "ship_loadout"
	plottedRoute = "plotted_route"
)

// callTool calls the tool name with args and fails the test on a protocol
// error.
func callTool(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) *mcp.CallToolResult {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		t.Fatalf("calling %s is a protocol error, want a result: %v", name, err)
	}
	return res
}

// answerTo returns the answer of the tool name to args, given the fake's
// views, as text and decoded.
func answerTo(t *testing.T, fake *fakeTracker, name string, args map[string]any) (string, map[string]any) {
	t.Helper()
	cs, _ := connect(t, fake)
	return mcptest.Answer(t, callTool(t, cs, name, args))
}

// errorTextOf returns the text of the error result of the tool name to
// args, failing the test when the result is not an error.
func errorTextOf(t *testing.T, fake *fakeTracker, name string, args map[string]any) string {
	t.Helper()
	cs, _ := connect(t, fake)
	res := callTool(t, cs, name, args)
	text := mcptest.OnlyText(t, res)
	if !res.IsError {
		t.Fatalf("the result is not an error: %s", text)
	}
	return text
}

// listedTool returns the tool name as a client sees it.
func listedTool(t *testing.T, cs *mcp.ClientSession, name string) *mcp.Tool {
	t.Helper()
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatalf("ListTools: %v", err)
	}
	for _, tool := range res.Tools {
		if tool.Name == name {
			return tool
		}
	}
	t.Fatalf("%s is not listed", name)
	return nil
}

// requireReadOnlyAndLocal checks that a tool says it changes nothing and
// calls no outside service.
func requireReadOnlyAndLocal(t *testing.T, tool *mcp.Tool) {
	t.Helper()
	if a := tool.Annotations; a == nil || !a.ReadOnlyHint || a.OpenWorldHint == nil || *a.OpenWorldHint {
		t.Errorf("annotations = %+v, want read-only, and open-world false: the tool calls no outside service", a)
	}
}

// listedTexts returns every text of a tool that a model reads before it calls
// it: the description and the two schemas.
func listedTexts(t *testing.T, tool *mcp.Tool) []string {
	t.Helper()
	texts := []string{tool.Description}
	for _, schema := range []any{tool.InputSchema, tool.OutputSchema} {
		b, err := json.Marshal(schema)
		if err != nil {
			t.Fatalf("marshal schema: %v", err)
		}
		texts = append(texts, string(b))
	}
	return texts
}

// schemaView is the part of an input schema the tests read.
type schemaView struct {
	Type       any                   `json:"type"`
	Enum       []any                 `json:"enum"`
	Items      *schemaView           `json:"items"`
	Minimum    *float64              `json:"minimum"`
	Maximum    *float64              `json:"maximum"`
	MaxItems   *int                  `json:"maxItems"`
	Default    any                   `json:"default"`
	Properties map[string]schemaView `json:"properties"`
}

// viewOf decodes a schema into a schemaView.
func viewOf(t *testing.T, schema any) schemaView {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	var v schemaView
	if err := json.Unmarshal(b, &v); err != nil {
		t.Fatalf("decode schema: %v\n%s", err, b)
	}
	return v
}

// rowsOf returns the list under key of an answer, failing the test when it
// is not a list of objects.
func rowsOf(t *testing.T, got map[string]any, key string) []map[string]any {
	t.Helper()
	list, ok := got[key].([]any)
	if !ok {
		t.Fatalf("%s is %T, want a list: %v", key, got[key], got[key])
	}
	out := make([]map[string]any, len(list))
	for i, e := range list {
		m, ok := e.(map[string]any)
		if !ok {
			t.Fatalf("%s[%d] is %T, want an object", key, i, e)
		}
		out[i] = m
	}
	return out
}

// rowWith returns the row of rows whose field is value, failing the test
// when there is none.
func rowWith(t *testing.T, rows []map[string]any, field string, value any) map[string]any {
	t.Helper()
	for _, r := range rows {
		if r[field] == value {
			return r
		}
	}
	t.Fatalf("no row has %s %v: %v", field, value, rows)
	return nil
}

// fieldsOf returns field of every row, in order.
func fieldsOf(rows []map[string]any, field string) []any {
	out := make([]any, len(rows))
	for i, r := range rows {
		out[i] = r[field]
	}
	return out
}

// timestamp writes t as an answer does: in UTC, RFC 3339.
func timestamp(t time.Time) string { return t.UTC().Format(time.RFC3339) }

// The made-up times of a loadout view.
var (
	loadoutAt = fixedNow.Add(-3 * time.Hour)
	drawAt    = fixedNow.Add(-30 * time.Minute)
	changedAt = fixedNow.Add(-1 * time.Hour)
)

// fitted returns a module in its slot, as a view of the Tracker gives it:
// its slot kind and what the tables say about its code, on, at priority 0.
func fitted(slot, code string, e commander.FittedEngineering) commander.Fitted {
	m, ok := gamedata.ModuleByCode(code)
	return commander.Fitted{
		Slot: slot, SlotKind: gamedata.SlotKindOf(slot), Code: gamedata.Normalize(code),
		Module: m, InTable: ok,
		OnKnown: commander.KnownYes, On: commander.Some(true), Priority: commander.Some(0),
		Engineering: e,
	}
}

// plain is the engineering of a module known to have none.
func plain() commander.FittedEngineering {
	return commander.FittedEngineering{Known: commander.KnownYes, EffectKnown: commander.KnownYes, ValuesKnown: commander.KnownYes}
}

// engineered is the engineering of a module with a blueprint at a grade and
// progress, and the modified values given.
func engineered(blueprint string, grade int, progress float64, values ...commander.Modifier) commander.FittedEngineering {
	e := plain()
	e.Engineer = commander.Some("Felicity Farseer")
	e.EngineerID = commander.Some(commander.EngineerID(300100))
	e.Blueprint = commander.Some(blueprint)
	e.Grade = commander.Some(grade)
	e.Progress = commander.Some(progress)
	e.Values = values
	return e
}

// modifier is a modified value given as a number.
func modifier(label string, value, original float64, lessIsGood bool) commander.Modifier {
	return commander.Modifier{
		Label: label, Value: commander.Some(value), OriginalValue: commander.Some(original), LessIsGood: commander.Some(lessIsGood),
	}
}

// loadoutView is a view of a known ship and loadout, with made-up values:
// a frame shift drive engineered to grade 5 with an experimental effect, a
// stock power plant, a pulse laser engineered and one not, a module whose
// code no table holds, and two cosmetic slots, with a rebuy cost above 0 and
// no module with ammunition. Its power is known and fresh.
func loadoutView() commander.LoadoutView {
	fsd := engineered("FSD_LongRange", 5, 0.2,
		modifier("Mass", 26, 20, true),
		modifier("FSDOptimalMass", 1500.5, 1050, false),
		commander.Modifier{Label: "WeaponMode", ValueStr: commander.Some("$WeaponMode_Made_Up;")},
	)
	fsd.Effect = commander.Some("special_fsd_heavy")
	fsd.EffectName = commander.Some("Mass Manager")

	drive := fitted("FrameShiftDrive", "int_hyperdrive_size5_class5", fsd)
	drive.PowerMW = commander.Some(0.45)
	laser := fitted("MediumHardpoint1", "hpt_pulselaser_gimbal_medium", engineered("Weapon_Efficient", 3, 1))
	laser.Priority = commander.Some(2)
	return commander.LoadoutView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen, Counts: commander.ReadCounts{Lines: 12, FilesWalked: 1}},
		Ship: commander.ShipIdentity{
			Known: commander.KnownYes, TypeCode: "asp", TypeName: "Asp Explorer",
			ID: commander.Some(commander.ShipID(3)), Name: commander.Some("Example Wanderer"), Ident: commander.Some("EX-02"),
		},
		Loadout: commander.Loadout{
			Known: commander.KnownYes, ShipID: 3, AsOf: loadoutAt,
			Figures: commander.ShipFigures{
				MaxJumpRange: commander.Some(41.25), UnladenMass: commander.Some(350.5), CargoCapacity: commander.Some(16),
				FuelMain: commander.Some(32.0), FuelReserve: commander.Some(0.63), Rebuy: commander.Some(int64(2345678)),
			},
			Modules: []commander.Fitted{
				fitted("PaintJob", "paintjob_asp_default_01", plain()),
				drive,
				fitted("PowerPlant", "int_powerplant_size5_class2", plain()),
				laser,
				fitted("MediumHardpoint2", "hpt_pulselaser_fixed_medium", plain()),
				fitted("Decal1", "decal_explorer_elite", plain()),
				fitted("Slot01_Size6", "int_madeup_size6_class5", plain()),
			},
		},
		Power: commander.Power{
			Capacity: commander.KnownYes, CapacityMW: 15.3, CapacitySource: commander.CapacityFromTable,
			Draw: commander.KnownYes, DrawMW: 0.1 + 0.2 + 9.4, DrawRetractedMW: 0.1 + 0.2, DrawAsOf: drawAt,
		},
	}
}

// ammunitionView is loadoutView with two more modules, each with the
// ammunition the loadout gave it, with made-up figures: a multi-cannon in a
// hardpoint, with 90 in its clip and 2100 in its hopper, and a chaff
// launcher in a utility mount, with 1 and 0.
func ammunitionView() commander.LoadoutView {
	v := loadoutView()
	cannon := fitted("MediumHardpoint3", "hpt_multicannon_fixed_medium", plain())
	cannon.AmmoInClip, cannon.AmmoInHopper = commander.Some(90), commander.Some(2100)
	chaff := fitted("TinyHardpoint1", "hpt_chafflauncher_tiny", plain())
	chaff.AmmoInClip, chaff.AmmoInHopper = commander.Some(1), commander.Some(0)
	v.Loadout.Modules = append(v.Loadout.Modules, cannon, chaff)
	return v
}

// routeView is a view of a route of five stops, the player at the second:
// three jumps are left, of 12, 10 and 8 ly, one of them to a star a ship
// can scoop fuel from.
func routeView() commander.RouteView {
	stops := []commander.PlottedStop{
		stop("Sol", "G", commander.Opt[float64]{}),
		stop("Epsilon Eridani", "K", commander.Some(5.0)),
		stop("Barnard's Star", "M", commander.Some(12.0)),
		stop("Jackson's Lighthouse", "N", commander.Some(10.0)),
		stop("Example Dwarf", "DA", commander.Some(8.0)),
	}
	return commander.RouteView{
		Meta: commander.Meta{AsOf: asOf, TakenAt: fixedNow, Game: commander.GameIsOpen},
		Route: commander.PlottedRoute{
			Known: commander.KnownYes, HasRoute: true, PlottedAt: changedAt, Destination: stops[4],
			PlayerSystem: commander.PlayerSystem{Known: commander.KnownYes, System: "Epsilon Eridani"},
			OnRoute:      true, JumpsLeft: 3, DistanceLeftLY: 12 + 10 + 8.000000000000002, ScoopableLeft: 1,
			Ahead: stops[2:],
		},
	}
}

// stop returns a stop of a route, with what the star class table says of
// its class.
func stop(system, class string, jump commander.Opt[float64]) commander.PlottedStop {
	star, ok := gamedata.StarClassOf(class)
	return commander.PlottedStop{System: system, StarClass: class, Star: star, InTable: ok, JumpLY: jump}
}
