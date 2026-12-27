package app

import (
	"encoding/json"
	"io/fs"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/journal/journaltest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/spansh/spanshtest"
)

// The end-to-end tests of plan_route: the real server on RT1's recorded set.
// That RT1 and RT2 are answered at all is TestScenarios'. No test here waits
// for a plot, since the server's clock does not.

// The plot of RT1's set, and the two paths of the plotter.
const (
	routePlotID     = "79EF0238-0176-11F2-82EF-F54799A3D316"
	routeStartPath  = "/api/generic/route"
	routeResultPath = "/api/results/" + routePlotID
	// routeFormFile is the golden form of RT1's set.
	routeFormFile = "requests/route.json"
)

// The words by which these tests know a warning of a route.
const (
	noScoopWarning       = "has no fuel scoop"
	modulesChangeWarning = "A module changed after the game last wrote the loadout"
	holdNotKnownWarning  = "The cargo is counted as none"
	oneSourceWarning     = "rests on one source"
)

// The two answers a plot of the set can be given: that it runs, however often
// it is asked after, and the route.
var (
	plotRuns  = spanshtest.Route{Method: "GET", Path: routeResultPath, Answers: []spanshtest.Answer{{Status: 202, File: "responses/running.json"}}}
	plotEnded = spanshtest.Route{Method: "GET", Path: routeResultPath, Answers: []spanshtest.Answer{{File: "responses/finished.json"}}}
)

// routeForm returns the fields of the golden form of RT1's set.
func routeForm(t *testing.T) map[string]string {
	t.Helper()
	set, err := scenarios.Set("RT1")
	if err != nil {
		t.Fatal(err)
	}
	data, err := fs.ReadFile(set, routeFormFile)
	if err != nil {
		t.Fatal(err)
	}
	var form map[string]string
	if err := json.Unmarshal(data, &form); err != nil {
		t.Fatal(err)
	}
	return form
}

// replayRoute starts a replay server of RT1's set whose plot never ends, and
// whose golden form has the changes applied to it. An answer to it is still
// plotting, and holds the ship and the figures.
func replayRoute(t *testing.T, changes map[string]string) *spanshtest.Server {
	t.Helper()
	set, err := scenarios.Set("RT1")
	if err != nil {
		t.Fatal(err)
	}
	form := routeForm(t)
	for field := range changes {
		if _, ok := form[field]; !ok {
			t.Fatalf("the golden form has no field %s", field)
		}
	}
	maps.Copy(form, changes)
	edited, err := json.Marshal(form)
	if err != nil {
		t.Fatal(err)
	}
	srv := replay(t, editedSet(t, set, routeFormFile, func([]byte) []byte { return edited }))
	srv.Handle(plotRuns)
	return srv
}

// startedOnce checks that exactly one start of a plot reached srv.
func startedOnce(t *testing.T, srv *spanshtest.Server) {
	t.Helper()
	if n := srv.RequestsTo(routeStartPath); n != 1 {
		t.Errorf("%d starts of a plot reached Spansh, want 1", n)
	}
}

// changedArgs returns a copy of args, or of any object, with the changes
// applied; a nil value leaves the key out.
func changedArgs(args, changes map[string]any) map[string]any {
	out := maps.Clone(args)
	for k, v := range changes {
		if v == nil {
			delete(out, k)
		} else {
			out[k] = v
		}
	}
	return out
}

// figureOf returns the value and the origin of a figure of an answer.
func figureOf(t *testing.T, got map[string]any, name string) (float64, string) {
	t.Helper()
	rows, _ := got["figures"].([]any)
	for _, r := range rows {
		if row, _ := r.(map[string]any); row["figure"] == name {
			value, _ := row["value"].(float64)
			from, _ := row["from"].(string)
			return value, from
		}
	}
	t.Fatalf("the answer has no figure %s: %v", name, got["figures"])
	return 0, ""
}

// checkRouteWarnings checks that the answer has the warnings wanted, of the
// four of the ship, and none of the others.
func checkRouteWarnings(t *testing.T, got map[string]any, want ...string) {
	t.Helper()
	for _, words := range []string{noScoopWarning, modulesChangeWarning, holdNotKnownWarning, oneSourceWarning} {
		if has := anyWarningHolds(got, words); has != slices.Contains(want, words) {
			t.Errorf("a warning that %q is given: %t; the warnings are %v", words, has, got["warnings"])
		}
	}
}

// The made-up ship of these tests, whose figures are none of RT1's: 350.5 t
// unladen, with a tank of 16 t and a size 3 Guardian booster.
const (
	madeUpShipID    = 6104
	madeUpShipName  = "Made Up Wanderer"
	madeUpShipIdent = "TP-61"
	plainDrive      = "int_hyperdrive_size5_class5" // 5A: 1,050 t, 5 t a jump, a multiplier of 0.012
	bigDrive        = "int_hyperdrive_size8_class5" // 8A: 20.4 t a jump, by one source, a power of 2.9
)

// madeUpShip returns the loadout of the made-up ship with a drive whose
// optimal mass is 1,310.5 t, and the modules beside it.
func madeUpShip(at time.Time, drive string, beside ...journaltest.Module) journaltest.Loadout {
	tuned := journaltest.Engineering{
		BlueprintName: "FSD_LongRange", Level: 3, Quality: 1,
		Modifiers: []journaltest.Modifier{{Label: "FSDOptimalMass", Value: 1310.5, OriginalValue: 1050}},
	}
	return journaltest.Loadout{
		At: at, Ship: "asp", ShipID: madeUpShipID, ShipName: madeUpShipName, ShipIdent: madeUpShipIdent,
		UnladenMass: 350.5, FuelMain: 16,
		Modules: append([]journaltest.Module{
			{Slot: "FrameShiftDrive", Item: drive, Engineering: &tuned},
			{Slot: "Slot01_Size5", Item: "int_guardianfsdbooster_size3"},
		}, beside...),
	}
}

// madeUpShipForm is what the made-up ship changes in RT1's form, with the plain
// drive and an empty hold.
func madeUpShipForm() map[string]string {
	return map[string]string{
		"base_mass": "351.13", "tank_size": "16", "optimal_mass": "1310.5", "max_fuel_per_jump": "5",
		"fuel_multiplier": "0.012", "range_boost": "7.75", "cargo": "0",
	}
}

// madeUpShipFolder writes a journal folder in which the player logs in in Sol
// aboard the made-up ship, with cargo tonnes in the hold, an hour before now,
// and the lines after follow. It returns its path.
func madeUpShipFolder(t *testing.T, now time.Time, cargo int, drive string, beside []journaltest.Module, after ...string) string {
	t.Helper()
	at := now.Add(-time.Hour)
	f := journaltest.New(t)
	f.Journal(journaltest.Name(at, 1), append([]string{
		journaltest.Fileheader{At: at}.Line(),
		journaltest.Commander{At: at}.Line(),
		journaltest.LoadGame{At: at, Ship: "Asp", ShipLocalised: "Asp Explorer", ShipID: madeUpShipID, ShipName: madeUpShipName, ShipIdent: madeUpShipIdent}.Line(),
		journaltest.Location{At: at, StarSystem: "Sol", Docked: true}.Line(),
		holdLine(at, cargo),
		journaltest.Missions{At: at}.Line(),
		madeUpShip(at.Add(time.Second), drive, beside...).Line(),
	}, after...)...)
	return f.Dir()
}

// holdLine is the line of a hold with so many tonnes of gold.
func holdLine(at time.Time, tonnes int) string {
	return journaltest.Cargo{At: at, Inventory: []journaltest.CargoItem{{Name: "gold", Count: tonnes}}}.Line()
}

// TestRouteFromTheJournalsNamesNoShip checks what a route for the player's own
// ship sends (E1): RT2, whose start and figures come from its journal folder,
// sends exactly the form of RT1, whose call types them, since the replay server
// fails the test on any other; and that form holds no name, ident or id of the
// ship.
func TestRouteFromTheJournalsNamesNoShip(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		sc := scenarioByID(t, "RT2")
		cs, _, srv := askScenario(t, sc, p)
		_, got := mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
		startedOnce(t, srv)

		ship, _ := got["ship"].(map[string]any)
		id, ok := ship["id"].(float64)
		if !ok {
			t.Fatalf("the answer names no ship by its id, so this test checks nothing: %v", got["ship"])
		}
		secrets := append(shipNamesIn(t, sc.Journals), strconv.FormatFloat(id, 'f', -1, 64))
		for field, value := range routeForm(t) {
			for _, secret := range secrets {
				if strings.Contains(value, secret) {
					t.Errorf("the form's %s is %q, which holds %q, of the ship", field, value, secret)
				}
			}
		}
	})
}

// shipNamesIn returns the name and the ident of the ship on the loadout line of
// a stored journal folder, and the commander's name.
func shipNamesIn(t *testing.T, folder string) []string {
	t.Helper()
	jf, err := scenarios.Journals(folder)
	if err != nil {
		t.Fatal(err)
	}
	files, err := fs.Glob(jf.Files, "Journal.*.log")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, file := range files {
		data, err := fs.ReadFile(jf.Files, file)
		if err != nil {
			t.Fatal(err)
		}
		for line := range strings.Lines(string(data)) {
			var entry struct {
				Event     string `json:"event"`
				Name      string
				ShipName  string
				ShipIdent string
			}
			if err := json.Unmarshal([]byte(line), &entry); err != nil {
				t.Fatal(err)
			}
			switch entry.Event {
			case "Commander":
				names = append(names, entry.Name)
			case "Loadout":
				names = append(names, entry.ShipName, entry.ShipIdent)
			}
		}
	}
	if len(names) != 3 || slices.Contains(names, "") {
		t.Fatalf("the folder %s names %q, want a commander, a ship and its ident", folder, names)
	}
	return names
}

// TestRouteIsCollectedByItsPlotID checks that a plot that still runs when the
// call that asked for it ends is collected by a second call with its plot_id,
// then a page of it by a third, and that one start in all reached Spansh (E2).
// What both of the first two answers say is the same: the live test of
// cmd/elite-mcp puts the two together, and holds them to it.
func TestRouteIsCollectedByItsPlotID(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		sc := scenarioByID(t, "RT1")
		srv := replayRoute(t, nil)
		cs, _ := connectTo(t, srv, p)

		_, asked := mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
		if asked["status"] != "still_plotting" || asked["plot_id"] != routePlotID || asked["hint"] == nil {
			t.Fatalf("the first answer is %v, want still_plotting, the plot's id and a hint", asked)
		}
		for _, key := range []string{"stops", "stops_total", "jumps"} {
			if v, ok := asked[key]; ok {
				t.Errorf("an answer without a route has %s %v", key, v)
			}
		}

		srv.Handle(plotEnded)
		_, collected := mcptest.Answer(t, callTool(t, cs, sc.Tool, map[string]any{"plot_id": routePlotID}))
		stops, _ := collected["stops"].([]any)
		if collected["status"] != "complete" || collected["jumps"] != 7.0 || len(stops) != 8 {
			t.Errorf("the second answer is %v, want the complete route of 7 jumps", collected)
		}
		for key, want := range asked {
			switch key {
			case "status", "hint", "warnings", "figures":
				continue
			}
			if got, ok := collected[key]; ok && !reflect.DeepEqual(got, want) {
				t.Errorf("the collected route's %s is %v, and the answer to the call that asked for it says %v", key, got, want)
			}
		}
		figures, _ := asked["figures"].([]any)
		for i, f := range figures {
			figures[i] = changedArgs(f.(map[string]any), map[string]any{"from": nil})
		}
		if !reflect.DeepEqual(collected["figures"], any(figures)) {
			t.Errorf("the collected route's figures are %v, want those of the call that asked for it without their origins, %v", collected["figures"], figures)
		}
		_, page := mcptest.Answer(t, callTool(t, cs, sc.Tool, map[string]any{"plot_id": routePlotID, "limit": 2, "page": 1}))
		stops, _ = page["stops"].([]any)
		if page["jumps"] != 7.0 || len(stops) != 2 || page["next_page"] != 2.0 {
			t.Errorf("a page of two stops is %v, want stops 2 and 3 of the same route and a next page", page)
		} else if first, _ := stops[0].(map[string]any); first["jump"] != 2.0 {
			t.Errorf("page 1 of two stops starts at jump %v, want 2", first["jump"])
		}
		startedOnce(t, srv)
	})
}

// TestSecondRouteIsRefusedWhileOneRuns checks that a route asked for while
// another is plotted is refused with the first's plot_id, and that one start in
// all reached Spansh (E3).
func TestSecondRouteIsRefusedWhileOneRuns(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		sc := scenarioByID(t, "RT1")
		srv := replayRoute(t, nil)
		cs, _ := connectTo(t, srv, p)
		mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))

		text := errorText(t, callTool(t, cs, sc.Tool, changedArgs(sc.Args, map[string]any{"use_neutron_stars": false})))
		for _, want := range []string{strconv.Quote(routePlotID), `from "Sol" to "Maia"`, "Collect that one first"} {
			if !strings.Contains(text, want) {
				t.Errorf("the refusal lacks %s: %s", want, text)
			}
		}
		startedOnce(t, srv)
	})
}

// TestRouteLogsNothingOfTheCall checks the log of calls for a route (E4): RT2's
// answer, a page of it, a second route held back by a first, and a plot whose
// answer breaks the contract. No line holds a figure of the ship, a system, the
// plot's id or anything that names the ship. The times and the read counts of a
// line are left out of the search, since any number can be in them.
func TestRouteLogsNothingOfTheCall(t *testing.T) {
	sc := scenarioByID(t, "RT2")
	form := routeForm(t)
	secrets := append(shipNamesIn(t, sc.Journals),
		"Sol", "Maia", "Tauri", routePlotID, "7305", "Asp", "5A SCO",
		// The figures, as the call, the form and the answer write them.
		"400", form["base_mass"], form["tank_size"], form["optimal_mass"], form["max_fuel_per_jump"], form["fuel_power"],
		form["fuel_multiplier"], form["range_boost"], form["cargo"], "62.35", "52.86", "383.3",
		form["source"], form["destination"])

	check := func(t *testing.T, logs *mcptest.LogBuffer, calls int) {
		t.Helper()
		if n := len(logs.ToolCalls(t)); n != calls {
			t.Fatalf("%d tool call log lines, want %d", n, calls)
		}
		for _, record := range logs.Records(t) {
			for _, key := range []string{"time", "duration", "counts"} {
				delete(record, key)
			}
			line, err := json.Marshal(record)
			if err != nil {
				t.Fatal(err)
			}
			for _, secret := range secrets {
				if strings.Contains(string(line), secret) {
					t.Errorf("a log line holds %q: %s", secret, line)
				}
			}
		}
	}

	t.Run("answers", func(t *testing.T) {
		cs, logs, _ := askScenario(t, sc, mcptest.Newest)
		mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
		mcptest.Answer(t, callTool(t, cs, sc.Tool, map[string]any{"plot_id": routePlotID, "limit": 2}))
		check(t, logs, 2)
	})
	t.Run("a_route_held_back", func(t *testing.T) {
		cs, logs, srv := askScenario(t, sc, mcptest.Newest)
		srv.Handle(plotRuns)
		mcptest.Answer(t, callTool(t, cs, sc.Tool, sc.Args))
		errorText(t, callTool(t, cs, sc.Tool, changedArgs(sc.Args, map[string]any{"use_neutron_stars": false})))
		check(t, logs, 2)
	})
	t.Run("an_answer_that_breaks_the_contract", func(t *testing.T) {
		cs, logs, srv := askScenario(t, sc, mcptest.Newest)
		// The answer to a system lookup is no answer to the question after
		// a plot.
		srv.Handle(spanshtest.Route{Method: "GET", Path: routeResultPath, Answers: []spanshtest.Answer{{File: "responses/maia_lookup.json"}}})
		text := errorText(t, callTool(t, cs, sc.Tool, sc.Args))
		if !strings.Contains(text, routePlotID) {
			t.Errorf("the error does not hold the plot's id: %s", text)
		}
		if call := oneToolCall(t, logs); call["level"] != "WARN" {
			t.Errorf("the breach is not logged at warn level: %v", call)
		}
		check(t, logs, 1)
	})
}

// TestRouteOfAStoredShip checks a route for a ship in storage, named by its
// ship_id, while the player flies another with cargo aboard (E6): the form
// holds the stored ship's figures and no cargo, the answer names that ship, and
// nothing warns of the hold, since a stored ship counts as empty.
func TestRouteOfAStoredShip(t *testing.T) {
	const flownID = 6105
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		srv := replayRoute(t, madeUpShipForm())
		now := srv.RecordedAt()
		swapped := now.Add(-30 * time.Minute)
		dir := madeUpShipFolder(t, now, 8, plainDrive, nil,
			journaltest.StoredShips{
				At:          swapped.Add(-time.Minute),
				ShipsHere:   []journaltest.ListedShip{{ShipID: flownID, ShipType: "python", ShipTypeLocalised: "Python"}},
				ShipsRemote: []journaltest.ListedShip{},
			}.Line(),
			journaltest.ShipyardSwap{At: swapped, ShipType: "python", ShipTypeLocalised: "Python", ShipID: flownID, OldShip: "Asp", OldShipID: madeUpShipID}.Line(),
			journaltest.Loadout{At: swapped.Add(time.Second), Ship: "python", ShipID: flownID, UnladenMass: 612.5, FuelMain: 32}.Line(),
			holdLine(swapped.Add(2*time.Second), 40),
		)
		cs, _ := connectFromPlayer(t, srv, dir, p)
		_, got := mcptest.Answer(t, callTool(t, cs, "plan_route",
			changedArgs(scenarioByID(t, "RT2").Args, map[string]any{"ship_id": madeUpShipID})))
		startedOnce(t, srv)

		ship, _ := got["ship"].(map[string]any)
		if ship["id"] != float64(madeUpShipID) || ship["type"] != "Asp Explorer" {
			t.Errorf("the ship is %v, want the stored Asp Explorer", got["ship"])
		}
		if _, ok := ship["cargo_as_of"]; ok {
			t.Errorf("the ship has a time of its cargo, which is no ship's: %v", ship)
		}
		if cargo, from := figureOf(t, got, "cargo_t"); cargo != 0 || from != "default" {
			t.Errorf("the cargo is %v from %s, want 0 from default", cargo, from)
		}
		if mass, from := figureOf(t, got, "unladen_mass_t"); mass != 350.5 || from != "ship" {
			t.Errorf("the mass is %v from %s, want 350.5 from ship", mass, from)
		}
		checkRouteWarnings(t, got, noScoopWarning)
	})
}

// TestRouteAfterANewDrive checks a ship whose drive was bought after its last
// loadout line (E7): what the drive jumps with is not known, so the route is
// refused with the drive among what to give, and nothing is started; with the
// drive and a range given it starts, and the answer says when the modules
// changed.
func TestRouteAfterANewDrive(t *testing.T) {
	const givenRange = 45
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		drive, ok, _ := driveByName("5A SCO")
		if !ok {
			t.Fatal("the drive table has no 5A SCO")
		}
		// The optimal mass that range means for this ship, which the form holds
		// to the last digit.
		ship, err := search.CompleteRouteShip(search.TypedFigures{
			UnladenMass: new(350.5), MainTank: new(16.0), BoosterBonus: new(7.75), JumpRange: new(float64(givenRange)),
		}, &drive, nil)
		if err != nil {
			t.Fatal(err)
		}
		form := madeUpShipForm()
		form["cargo"], form["max_fuel_per_jump"], form["fuel_multiplier"] = "8", "5.2", "0.013"
		form["optimal_mass"] = strconv.FormatFloat(ship.OptimalMass.Value, 'f', -1, 64)

		srv := replayRoute(t, form)
		now := srv.RecordedAt()
		bought := now.Add(-20 * time.Minute)
		dir := madeUpShipFolder(t, now, 8, plainDrive, nil, journaltest.ModuleBuy{
			At: bought, Slot: "FrameShiftDrive", BuyItem: "int_hyperdrive_overcharge_size5_class5", SellItem: plainDrive, ShipID: madeUpShipID,
		}.Line())
		cs, _ := connectFromPlayer(t, srv, dir, p)
		args := scenarioByID(t, "RT2").Args

		text := errorText(t, callTool(t, cs, "plan_route", args))
		for _, want := range []string{"drive (or, in its place,", "max_jump_range_ly or optimal_mass_t", "the frame shift drive changed after the game last wrote the ship's loadout"} {
			if !strings.Contains(text, want) {
				t.Errorf("the refusal lacks %q: %s", want, text)
			}
		}
		if n := srv.Requests(); n != 0 {
			t.Errorf("%d requests reached Spansh for a route that is refused, want none", n)
		}

		_, got := mcptest.Answer(t, callTool(t, cs, "plan_route",
			changedArgs(args, map[string]any{"drive": "5A SCO", "max_jump_range_ly": givenRange})))
		startedOnce(t, srv)
		answered, _ := got["ship"].(map[string]any)
		if want := bought.UTC().Format(time.RFC3339); answered["modules_changed_at"] != want {
			t.Errorf("modules_changed_at is %v, want %s, when the drive was bought", answered["modules_changed_at"], want)
		}
		if _, from := figureOf(t, got, "optimal_mass_t"); from != "worked_out_from_range" {
			t.Errorf("the optimal mass is from %s, want worked_out_from_range", from)
		}
		checkRouteWarnings(t, got, noScoopWarning, modulesChangeWarning)
	})
}

// TestRouteOfAShipWithAnUnknownModule checks a ship with no fuel scoop and a
// module whose code no table holds, which may be one (E8): the answer neither
// says that a scoop is fitted or not, nor warns of it.
func TestRouteOfAShipWithAnUnknownModule(t *testing.T) {
	mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
		form := madeUpShipForm()
		form["cargo"] = "8"
		srv := replayRoute(t, form)
		dir := madeUpShipFolder(t, srv.RecordedAt(), 8, plainDrive, []journaltest.Module{{Slot: "Slot02_Size4", Item: "int_madeupdevice_size4_class5"}})
		cs, _ := connectFromPlayer(t, srv, dir, p)
		_, got := mcptest.Answer(t, callTool(t, cs, "plan_route", scenarioByID(t, "RT2").Args))
		startedOnce(t, srv)
		ship, ok := got["ship"].(map[string]any)
		if !ok {
			t.Fatalf("the answer has no ship: %v", got)
		}
		if v, ok := ship["fuel_scoop_fitted"]; ok {
			t.Errorf("fuel_scoop_fitted is %v, want it absent: no table holds a module of the ship", v)
		}
		checkRouteWarnings(t, got)
	})
}

// TestRouteWarnsOfAFigureOfOneSource checks the warning of an ordinary class 8
// drive, whose maximum fuel per jump one source alone gives (E10): with the
// drive named in the call, and with a ship that has it.
func TestRouteWarnsOfAFigureOfOneSource(t *testing.T) {
	classEight := map[string]string{"max_fuel_per_jump": "20.4", "fuel_power": "2.9", "fuel_multiplier": "0.012"}
	t.Run("named", func(t *testing.T) {
		// The figures of RT1 but the drive, whose optimal mass a range gives.
		drive, ok, _ := driveByName("8A")
		if !ok {
			t.Fatal("the drive table has no 8A")
		}
		ship, err := search.CompleteRouteShip(search.TypedFigures{
			UnladenMass: new(400.0), MainTank: new(32.0), BoosterBonus: new(10.5), JumpRange: new(40.0),
		}, &drive, nil)
		if err != nil {
			t.Fatal(err)
		}
		form := maps.Clone(classEight)
		form["optimal_mass"] = strconv.FormatFloat(ship.OptimalMass.Value, 'f', -1, 64)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replayRoute(t, form)
			cs, _ := connectTo(t, srv, p)
			_, got := mcptest.Answer(t, callTool(t, cs, "plan_route", changedArgs(scenarioByID(t, "RT1").Args,
				map[string]any{"drive": "8A", "optimal_mass_t": nil, "max_jump_range_ly": 40})))
			startedOnce(t, srv)
			if got["drive"] != "8A" {
				t.Errorf("the drive is %v, want 8A", got["drive"])
			}
			checkRouteWarnings(t, got, oneSourceWarning)
		})
	})
	t.Run("the_ships_own", func(t *testing.T) {
		form := madeUpShipForm()
		form["cargo"] = "8"
		maps.Copy(form, classEight)
		mcptest.EachPath(t, func(t *testing.T, p mcptest.Path) {
			srv := replayRoute(t, form)
			dir := madeUpShipFolder(t, srv.RecordedAt(), 8, bigDrive, nil)
			cs, _ := connectFromPlayer(t, srv, dir, p)
			_, got := mcptest.Answer(t, callTool(t, cs, "plan_route", scenarioByID(t, "RT2").Args))
			startedOnce(t, srv)
			if got["drive"] != "8A" {
				t.Errorf("the drive is %v, want 8A", got["drive"])
			}
			checkRouteWarnings(t, got, noScoopWarning, oneSourceWarning)
		})
	})
}
