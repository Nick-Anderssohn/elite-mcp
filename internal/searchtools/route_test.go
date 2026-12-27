package searchtools_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The tests of plan_route. The ship here is made up, with the figures of the
// plot the plan measured: 400 t, a 32 t tank, a 5A SCO of 1,821.25 t, a size 5
// booster and 64 t of cargo.

// planRoute is the tool's name, as a client calls it.
const planRoute = "plan_route"

// plotID is the id of every plot of these tests.
const plotID = "PLOT-0001"

// maiaSystem is a public system, 383.31 ly from Sol.
var maiaSystem = search.System{ID: 8216113749, Name: "Maia", X: -81.78125, Y: -149.4375, Z: -343.375}

// The drives the tests' server knows.
var (
	drive5ASCO = search.Drive{Name: "5A SCO", FuelPower: 2.45, FuelMultiplier: 0.013, MaxFuelPerJump: 5.2, NeutronFactor: 4}
	drive5A    = search.Drive{Name: "5A", FuelPower: 2.45, FuelMultiplier: 0.012, MaxFuelPerJump: 5, NeutronFactor: 4}
	drive8A    = search.Drive{Name: "8A", FuelPower: 2.9, FuelMultiplier: 0.012, MaxFuelPerJump: 20.4, NeutronFactor: 4, MaxFuelOneSource: true}
)

// findDrive is the tests' DriveByName: it knows the three drives above by
// their exact names, and offers two of them for any other name.
func findDrive(name string) (search.Drive, bool, []string) {
	for _, d := range []search.Drive{drive5ASCO, drive5A, drive8A} {
		if d.Name == name {
			return d, true, nil
		}
	}
	return search.Drive{}, false, []string{"5A", "5A SCO"}
}

// changed returns args with change on top: a nil value takes an argument out.
func changed(args, change map[string]any) map[string]any {
	out := maps.Clone(args)
	maps.Copy(out, change)
	maps.DeleteFunc(out, func(_ string, v any) bool { return v == nil })
	return out
}

// typedRouteArgs is a call for a route to Maia that gives every figure a route
// needs and names no system to start from, with change on top.
func typedRouteArgs(change map[string]any) map[string]any {
	return changed(map[string]any{
		"to_system": "Maia", "use_neutron_stars": true,
		"unladen_mass_t": 400, "fuel_capacity_t": 32, "drive": "5A SCO", "optimal_mass_t": 1821.25,
	}, change)
}

// myShipArgs is a call for a route from Sol to Maia for the player's own ship.
func myShipArgs(change map[string]any) map[string]any {
	return changed(map[string]any{"from_system": "Sol", "to_system": "Maia", "use_neutron_stars": true}, change)
}

func figure(v float64) search.PlayerFigure { return search.PlayerFigure{Value: &v} }

func noFigure(why search.FigureReason) search.PlayerFigure { return search.PlayerFigure{Reason: why} }

// shipNo is the id of the player's ship, a number no text could hold by
// chance.
const shipNo = uint64(4471)

// myShip is the ship the player flies, whole, with change on top.
func myShip(change ...func(*search.PlayerShip)) search.PlayerShip {
	drive := drive5ASCO
	s := search.PlayerShip{
		Standing: search.ShipFlown, TypeName: "Example Hauler", ID: ptr(shipNo),
		LoadoutAsOf: fixedNow.Add(-2 * time.Hour),
		Drive:       search.PlayerDrive{Drive: &drive},
		UnladenMass: figure(400), MainTank: figure(32), OptimalMass: figure(1821.25), MaxFuelPerJump: figure(5.3),
		BoosterBonus: figure(10.5),
		Hold:         search.PlayerHold{Tonnes: ptr(64), AsOf: fixedNow.Add(-time.Hour)},
		FuelScoop:    ptr(true),
	}
	for _, c := range change {
		c(&s)
	}
	return s
}

// justBoughtADrive is what the game's files know of a ship whose drive was
// bought after its last loadout line: the drive, and none of its own figures.
func justBoughtADrive(s *search.PlayerShip) {
	drive := drive5A
	s.Drive.Drive = &drive
	s.ModulesChangedAt = fixedNow.Add(-30 * time.Minute)
	s.OptimalMass = noFigure(search.ReasonChangedSinceLoadout)
	s.MaxFuelPerJump = noFigure(search.ReasonChangedSinceLoadout)
}

// fakeShip is a PlayerShip that keeps the ids it is asked for and gives ship,
// or err.
type fakeShip struct {
	mu   sync.Mutex
	ids  []*uint64
	ship search.PlayerShip
	err  error
}

func (f *fakeShip) read(_ context.Context, id *uint64) (search.PlayerShip, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ids = append(f.ids, id)
	return f.ship, f.err
}

func (f *fakeShip) asked() []*uint64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.ids)
}

// stillPlotting is the answer to a new route whose plot runs. The fake
// searcher adds its ship.
func stillPlotting(from, to search.System) search.Route {
	ly := from.DistanceTo(to)
	return search.Route{
		Status: search.RouteStillPlotting, PlotID: plotID, From: from, To: to, LY: ly, MinJumps: 7,
		Settings: search.RouteSettings{UseNeutronStars: true, Injections: search.InjectionsNone, Style: search.StyleBeam},
	}
}

// foundRoute is a complete route from Sol to Maia of 8 stops, the page and
// limit given of them, with the ship a plot's echo gives: values alone.
func foundRoute(page, limit int) search.Route {
	r := stillPlotting(solSystem, maiaSystem)
	r.Status = search.RouteComplete
	value := func(v float64) search.SourcedFigure { return search.SourcedFigure{Value: v} }
	r.Ship = search.RouteShip{
		UnladenMass: value(399.99999999999994), MainTank: value(32), OptimalMass: value(1821.25), MaxFuelPerJump: value(5.2),
		FuelPower: value(2.45), FuelMultiplier: value(0.013), BoosterBonus: value(10.5), NeutronFactor: value(4),
		Cargo: search.SourcedCargo{Tonnes: 64}, MaxRange: 62.3512, FullTankRange: 52.8649,
	}
	r.Jumps, r.BoostedJumps, r.InjectedJumps, r.RefuelStops, r.FuelUsed = 7, 1, 0, 3, 25.8512
	r.PlottedAt = time.Date(2026, 12, 26, 21, 51, 52, 0, time.UTC)
	r.StopsTotal, r.Page, r.Limit = 8, page, limit
	var all []search.RouteStop
	for i := range 8 {
		s := search.RouteStop{
			Jump: i, System: search.System{ID: uint64(100 + i), Name: fmt.Sprintf("Example Stop %d", i)},
			FuelLeft: 32, ToDestinationLY: 383.309 - 50*float64(i), Scoopable: ptr(i%2 == 1), Refuel: i == 1 || i == 3 || i == 5, Supercharge: i == 6,
		}
		if i > 0 {
			s.JumpLY, s.FuelUsed = 51.7747, 4.9424
		} else {
			s.Scoopable = nil
		}
		all = append(all, s)
	}
	all[0].System, all[7].System = solSystem, maiaSystem
	all[7].Scoopable, all[7].ToDestinationLY = nil, 0
	start := min(page*limit, len(all))
	r.Stops = all[start:min(start+limit, len(all))]
	return r
}

// askRoute asks plan_route of a server on f whose player is at home and flies
// ship, nil for a server that cannot read one.
func askRoute(t *testing.T, f *fakeSearcher, ship *fakeShip, args map[string]any) (*mcp.CallToolResult, *fakePlayer, *mcptest.LogBuffer) {
	t.Helper()
	player := atHome()
	journal := searchtools.Journal{System: player.system, DirFlag: journalDirFlag}
	if ship != nil {
		journal.Ship = ship.read
	}
	cs, logs := connectWithAll(t, f, fixedNow, journal)
	return callTool(t, cs, planRoute, args), player, logs
}

// routeAnswer is the answer to args for the player's ship.
func routeAnswer(t *testing.T, r search.Route, ship search.PlayerShip, args map[string]any) map[string]any {
	t.Helper()
	res, _, _ := askRoute(t, &fakeSearcher{route: r}, &fakeShip{ship: ship}, args)
	_, got := mcptest.Answer(t, res)
	return got
}

// routeRefusal is the text of the refusal of args for the player's ship.
func routeRefusal(t *testing.T, f *fakeSearcher, ship *fakeShip, args map[string]any) string {
	t.Helper()
	res, _, _ := askRoute(t, f, ship, args)
	return errorResultText(t, res)
}

func holdsAll(t *testing.T, text string, wants ...string) {
	t.Helper()
	for _, want := range wants {
		if !strings.Contains(text, want) {
			t.Errorf("the text lacks %q: %s", want, text)
		}
	}
}

func holdsNone(t *testing.T, text string, unwanted ...string) {
	t.Helper()
	for _, u := range unwanted {
		if strings.Contains(text, u) {
			t.Errorf("the text holds %q: %s", u, text)
		}
	}
}

// logHoldsNone checks that no line of the log holds an unwanted text. The time
// and the duration of a line are left out of the search, since any digits can
// be in them.
func logHoldsNone(t *testing.T, logs *mcptest.LogBuffer, unwanted ...string) {
	t.Helper()
	for _, record := range logs.Records(t) {
		delete(record, "time")
		delete(record, "duration")
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatal(err)
		}
		holdsNone(t, string(line), unwanted...)
	}
}

// TestRouteRefusedBeforeAnythingIsRead is T1: a call its arguments alone show
// to be wrong is refused with the argument named, and neither the player's
// system nor their ship nor the searcher is asked for anything. No call names
// a system to start from or gives a ship whole, so each would read both.
func TestRouteRefusedBeforeAnythingIsRead(t *testing.T) {
	base := map[string]any{"to_system": "Maia", "use_neutron_stars": true}
	for _, c := range []struct {
		name  string
		args  map[string]any
		wants []string
	}{
		{"no_use_neutron_stars", changed(base, map[string]any{"use_neutron_stars": nil}), []string{"use_neutron_stars", "ask the user"}},
		{"no_to_system", changed(base, map[string]any{"to_system": nil}), []string{"to_system", "the system to go to"}},
		{"a_blank_to_system", changed(base, map[string]any{"to_system": "  "}), []string{"to_system"}},
		{"nothing_given", map[string]any{}, []string{"use_neutron_stars", "to_system", "plot_id"}},
		{"plot_id_with_to_system", map[string]any{"plot_id": plotID, "to_system": "Maia"}, []string{"plot_id", "to_system", "Leave to_system out"}},
		{"range_with_optimal_mass", changed(base, map[string]any{"max_jump_range_ly": 40, "optimal_mass_t": 1800}),
			[]string{"max_jump_range_ly and optimal_mass_t", "Leave one of them out"}},
		{"an_unknown_drive", changed(base, map[string]any{"drive": "5Z"}), []string{"drive", `"5Z"`, `"5A", "5A SCO"`}},
		{"a_negative_mass", changed(base, map[string]any{"unladen_mass_t": -1}), []string{"unladen_mass_t"}},
		{"an_unknown_style", changed(base, map[string]any{"route_style": "fastest"}), []string{"route_style"}},
		{"a_grade_without_injections", changed(base, map[string]any{"fsd_injection_grade": "premium"}),
			[]string{"fsd_injection_grade", "Set fsd_injections to when_required or always"}},
		{"a_grade_with_injections_none", changed(base, map[string]any{"fsd_injection_grade": "basic", "fsd_injections": "none"}),
			[]string{"fsd_injection_grade", "Set fsd_injections to when_required or always"}},
		{"supercharged_without_neutron_stars", changed(base, map[string]any{"use_neutron_stars": false, "already_supercharged": true}),
			[]string{"already_supercharged", "use_neutron_stars"}},
		{"a_negative_least_fuel", changed(base, map[string]any{"min_fuel_left_t": -1}), []string{"min_fuel_left_t"}},
		{"too_large_a_limit", changed(base, map[string]any{"limit": search.MaxRouteStops + 1}), []string{"limit"}},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, ship := &fakeSearcher{}, &fakeShip{ship: myShip()}
			res, player, logs := askRoute(t, f, ship, c.args)
			holdsAll(t, errorResultText(t, res), c.wants...)
			if n := player.callCount(); n != 0 {
				t.Errorf("the player's system was asked for %d times, want never", n)
			}
			if n := len(ship.asked()); n != 0 {
				t.Errorf("the player's ship was asked for %d times, want never", n)
			}
			if len(f.routeQueries)+len(f.plotQueries) != 0 {
				t.Errorf("the searcher was asked %+v and %+v, want nothing", f.routeQueries, f.plotQueries)
			}
			logHoldsNone(t, logs, "stand-in")
		})
	}
}

// TestPlotIDGoesWithNoArgumentOfANewRoute walks the schema: beside plot_id
// every argument but limit and page is refused by name, also one whose value
// is the default, since a plot cannot be changed.
func TestPlotIDGoesWithNoArgumentOfANewRoute(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for name, p := range viewOf(t, listedToolNamed(t, cs, planRoute).InputSchema).Properties {
		if name == "plot_id" {
			continue
		}
		t.Run(name, func(t *testing.T) {
			var v any = "Sol"
			switch types := fmt.Sprint(p.Type); {
			case len(p.Enum) > 0:
				v = p.Enum[0]
			case strings.Contains(types, "boolean"):
				v = false
			case p.Minimum != nil:
				v = *p.Minimum
			}
			f := &fakeSearcher{route: foundRoute(0, 25)}
			res, _, _ := askRoute(t, f, nil, map[string]any{"plot_id": plotID, name: v})
			if name == "limit" || name == "page" {
				mcptest.Answer(t, res)
				return
			}
			holdsAll(t, errorResultText(t, res), "the call gives "+name+" too")
			if len(f.plotQueries) != 0 {
				t.Errorf("the plot was asked for: %+v", f.plotQueries)
			}
		})
	}
}

// TestRouteQueryIsBuiltFromTheArguments checks that every argument reaches the
// domain as its own field, and a given 0 or false as one.
func TestRouteQueryIsBuiltFromTheArguments(t *testing.T) {
	f := &fakeSearcher{route: stillPlotting(solSystem, maiaSystem)}
	res, _, _ := askRoute(t, f, &fakeShip{ship: myShip()}, map[string]any{
		"from_system": "Sol", "to_system": "Maia", "use_neutron_stars": true, "ship_id": 0, "optimal_mass_t": 1500,
		"drive": "5A", "unladen_mass_t": 300, "fuel_capacity_t": 16, "max_fuel_per_jump_t": 4.5, "fuel_power": 2.4,
		"fuel_multiplier": 0.011, "guardian_booster_ly": 0, "neutron_boost_factor": 6, "cargo_t": 0, "min_fuel_left_t": 3,
		"refuel_every_scoopable_star": true, "fsd_injections": "always", "fsd_injection_grade": "premium",
		"already_supercharged": true, "ignore_secondary_stars": true, "route_style": "fuel", "limit": 7, "page": 2,
	})
	mcptest.Answer(t, res)
	drive, ship := drive5A, myShip()
	want := search.RouteQuery{
		From: "Sol", To: "Maia", UseNeutronStars: ptr(true), RefuelEveryScoopable: true, MinFuelLeft: 3,
		Injections: search.InjectionsAlways, InjectionGrade: search.GradePremium, AlreadySupercharged: true,
		IgnoreSecondaryStars: true, Style: search.StyleFuel,
		Figures: search.TypedFigures{
			UnladenMass: ptr(300.0), MainTank: ptr(16.0), FuelPower: ptr(2.4), FuelMultiplier: ptr(0.011), MaxFuelPerJump: ptr(4.5),
			NeutronFactor: ptr(6.0), BoosterBonus: ptr(0.0), Cargo: ptr(0), OptimalMass: ptr(1500.0),
		},
		Drive: &drive, Ship: &ship, Limit: 7, Page: 2,
	}
	if len(f.routeQueries) != 1 || !reflect.DeepEqual(f.routeQueries[0], want) {
		t.Errorf("queries = %+v\nwant one, %+v", f.routeQueries, want)
	}

	f = &fakeSearcher{route: stillPlotting(solSystem, maiaSystem)}
	res, _, _ = askRoute(t, f, nil, typedRouteArgs(map[string]any{"from_system": "Sol", "optimal_mass_t": nil, "max_jump_range_ly": 40}))
	mcptest.Answer(t, res)
	q := f.routeQueries[0]
	if q.Figures.JumpRange == nil || *q.Figures.JumpRange != 40 || q.Figures.Cargo != nil || q.Figures.BoosterBonus != nil || q.Ship != nil || q.Limit != search.DefaultRouteStops {
		t.Errorf("a call with a range and little else asks for %+v", q)
	}
}

// TestRouteWithoutAShip is T2: with no ship to read and little given, the
// refusal names what is missing and not what was given, and why there is no
// ship.
func TestRouteWithoutAShip(t *testing.T) {
	folder := &fakeShip{err: &searchtools.NoPlayerShipError{Reason: searchtools.NoShipJournalFolder, Cause: errors.New("the folder is missing")}}
	unread := &fakeShip{err: &searchtools.NoPlayerShipError{Reason: searchtools.ShipCouldNotBeRead, Cause: context.DeadlineExceeded}}
	for _, c := range []struct {
		name string
		ship *fakeShip
		why  string
	}{
		{"no_function_given", nil, "this server was started with no way to read the player's ship"},
		{"no_journal_folder", folder, "could not use a journal folder to read the player's ship from. The journal folder is set with --" + journalDirFlag},
		{"could_not_be_read", unread, "the player's ship could not be read just now"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := &fakeSearcher{}
			text := routeRefusal(t, f, c.ship, myShipArgs(map[string]any{"unladen_mass_t": 400}))
			holdsAll(t, text, c.why, "fuel_capacity_t", "drive", "max_jump_range_ly or optimal_mass_t")
			holdsNone(t, text, "unladen_mass_t", "ship_id")
			if len(f.routeQueries) != 0 {
				t.Error("a route was asked for")
			}
		})
	}
	t.Run("the_drive_named", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{}, folder, myShipArgs(map[string]any{"drive": "5A"}))
		holdsAll(t, text, "Missing are unladen_mass_t, fuel_capacity_t and max_jump_range_ly or optimal_mass_t.")
	})
	t.Run("a_ship_id_the_call_can_do_without", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{}, folder, typedRouteArgs(map[string]any{"ship_id": 3}))
		holdsAll(t, text, "The call gives every figure a route needs, so leave ship_id out")
	})
	t.Run("an_error_of_another_kind", func(t *testing.T) {
		res, _, logs := askRoute(t, &fakeSearcher{}, &fakeShip{err: errors.New("ship 4471 in Sol")}, myShipArgs(nil))
		holdsAll(t, errorResultText(t, res), "could not be read just now")
		logHoldsNone(t, logs, "4471", "Sol")
	})
}

// TestEveryFigureReasonHasItsWords is T3: each reason a figure of the ship can
// have has words of its own, and only a folder that cannot be read has the
// flag, and never its path.
func TestEveryFigureReasonHasItsWords(t *testing.T) {
	seen := map[string]search.FigureReason{}
	for _, reason := range search.AllFigureReasons() {
		t.Run(string(reason), func(t *testing.T) {
			ship := &fakeShip{ship: myShip(func(s *search.PlayerShip) { s.UnladenMass = noFigure(reason) })}
			text := routeRefusal(t, &fakeSearcher{}, ship, myShipArgs(nil))
			_, why, ok := strings.Cut(text, "Missing are unladen_mass_t, because ")
			if !ok {
				t.Fatalf("the refusal does not say why the mass is missing: %s", text)
			}
			if strings.HasPrefix(why, "the server does not know it") {
				t.Errorf("the reason has no words of its own: %s", text)
			}
			if other, dup := seen[why]; dup {
				t.Errorf("the reason has the words of %q: %s", other, why)
			}
			seen[why] = reason
			holdsNone(t, text, "--"+journalDirFlag, string(reason))
		})
	}
	t.Run("a_folder_problem", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{}, &fakeShip{err: &searchtools.NoPlayerShipError{
			Reason: searchtools.NoShipJournalFolder, Cause: fmt.Errorf("open %s: the folder is missing", aPath),
		}}, myShipArgs(nil))
		holdsAll(t, text, "--"+journalDirFlag)
		holdsNone(t, text, aPath, "Example", "not found")
	})
}

// TestWhenAShipIsRead is T4: a call that gives every figure reads no ship
// unless it names one, and a ship that lacks a figure is refused with what to
// give.
func TestWhenAShipIsRead(t *testing.T) {
	ask := func(t *testing.T, args map[string]any) []*uint64 {
		t.Helper()
		ship := &fakeShip{ship: myShip()}
		res, _, _ := askRoute(t, &fakeSearcher{route: stillPlotting(solSystem, maiaSystem)}, ship, args)
		mcptest.Answer(t, res)
		return ship.asked()
	}
	t.Run("every_figure_given", func(t *testing.T) {
		if ids := ask(t, typedRouteArgs(nil)); len(ids) != 0 {
			t.Errorf("the ship was asked for %d times, want never", len(ids))
		}
	})
	t.Run("every_figure_given_and_ship_id", func(t *testing.T) {
		if ids := ask(t, typedRouteArgs(map[string]any{"ship_id": 12})); len(ids) != 1 || ids[0] == nil || *ids[0] != 12 {
			t.Errorf("the ships asked for are %v, want ship 12 once", ids)
		}
	})
	t.Run("the_ship_flown", func(t *testing.T) {
		if ids := ask(t, myShipArgs(nil)); len(ids) != 1 || ids[0] != nil {
			t.Errorf("the ships asked for are %v, want the ship flown once", ids)
		}
	})
	t.Run("a_drive_just_bought", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{}, &fakeShip{ship: myShip(justBoughtADrive)}, myShipArgs(nil))
		holdsAll(t, text, "drive (or, in its place, max_fuel_per_jump_t) and max_jump_range_ly or optimal_mass_t, "+
			"because the frame shift drive changed after the game last wrote the ship's loadout")
		holdsNone(t, text, "unladen_mass_t", "fuel_capacity_t")
	})
	t.Run("a_drive_just_bought_and_given", func(t *testing.T) {
		got := routeAnswer(t, stillPlotting(solSystem, maiaSystem), myShip(justBoughtADrive),
			myShipArgs(map[string]any{"drive": "5A", "max_jump_range_ly": 40}))
		if got["status"] != "still_plotting" {
			t.Errorf("status = %v, want the route to be asked for", got["status"])
		}
	})
	for _, c := range []struct {
		standing search.ShipStanding
		wants    []string
	}{
		{search.ShipNotThePlayers, []string{"No ship of the player's has the ship_id 12", "stored_ships"}},
		{search.ShipCannotBeTold, []string{"cannot tell whether the ship_id 12", "opens the shipyard"}},
	} {
		t.Run(string(c.standing), func(t *testing.T) {
			ship := &fakeShip{ship: search.PlayerShip{Standing: c.standing}}
			holdsAll(t, routeRefusal(t, &fakeSearcher{}, ship, myShipArgs(map[string]any{"ship_id": 12})), c.wants...)
		})
	}
	t.Run("a_range_the_booster_reaches", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{}, &fakeShip{ship: myShip()}, myShipArgs(map[string]any{"max_jump_range_ly": 9}))
		holdsAll(t, text, "max_jump_range_ly", "10.5 light years", "guardian_booster_ly")
	})
}

// figuresOf returns the value and the origin of each figure of an answer, and
// fails the test when they are not the nine of contract 2, in its order.
func figuresOf(t *testing.T, got map[string]any) map[string][2]any {
	t.Helper()
	want := []string{"unladen_mass_t", "fuel_capacity_t", "optimal_mass_t", "max_fuel_per_jump_t", "fuel_power",
		"fuel_multiplier", "guardian_booster_ly", "neutron_boost_factor", "cargo_t"}
	rows, _ := got["figures"].([]any)
	out := map[string][2]any{}
	var names []string
	for _, r := range rows {
		row := r.(map[string]any)
		name := row["figure"].(string)
		names = append(names, name)
		out[name] = [2]any{row["value"], row["from"]}
	}
	if !slices.Equal(names, want) {
		t.Fatalf("the figures are %v, want %v", names, want)
	}
	return out
}

// TestRouteFiguresSayWhereTheyCameFrom is T5.
func TestRouteFiguresSayWhereTheyCameFrom(t *testing.T) {
	r := stillPlotting(solSystem, maiaSystem)
	holdNotWritten := func(s *search.PlayerShip) { s.Hold = search.PlayerHold{Reason: search.ReasonNotWrittenYet} }
	shipOf := func(t *testing.T, got map[string]any) map[string]any {
		t.Helper()
		s, ok := got["ship"].(map[string]any)
		if !ok {
			t.Fatalf("the answer names no ship: %v", got)
		}
		return s
	}
	for _, c := range []struct {
		name  string
		ship  search.PlayerShip
		args  map[string]any
		wants map[string][2]any
	}{
		{"a_figure_of_the_ship", myShip(), nil, map[string][2]any{"unladen_mass_t": {400.0, "ship"}, "max_fuel_per_jump_t": {5.3, "ship"}}},
		{"a_figure_given", myShip(), map[string]any{"unladen_mass_t": 350, "cargo_t": 0},
			map[string][2]any{"unladen_mass_t": {350.0, "given"}, "cargo_t": {0.0, "given"}, "fuel_capacity_t": {32.0, "ship"}}},
		{"a_figure_of_a_named_drive", myShip(), map[string]any{"drive": "5A", "optimal_mass_t": 1000},
			map[string][2]any{"fuel_multiplier": {0.012, "drive_table"}, "max_fuel_per_jump_t": {5.0, "drive_table"}, "optimal_mass_t": {1000.0, "given"}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			figures := figuresOf(t, routeAnswer(t, r, c.ship, myShipArgs(c.args)))
			for name, want := range c.wants {
				if figures[name] != want {
					t.Errorf("%s = %v, want %v", name, figures[name], want)
				}
			}
		})
	}
	t.Run("the_optimal_mass_of_a_range", func(t *testing.T) {
		got := routeAnswer(t, r, myShip(), myShipArgs(map[string]any{"max_jump_range_ly": 50}))
		if from := figuresOf(t, got)["optimal_mass_t"][1]; from != "worked_out_from_range" {
			t.Errorf("the optimal mass is from %v, want worked_out_from_range", from)
		}
		if got["max_jump_range_ly"] != 50.0 {
			t.Errorf("max_jump_range_ly = %v, want the 50 given", got["max_jump_range_ly"])
		}
	})
	t.Run("a_hold_the_journals_give", func(t *testing.T) {
		got := routeAnswer(t, r, myShip(), myShipArgs(nil))
		if f := figuresOf(t, got)["cargo_t"]; f != [2]any{64.0, "ship"} {
			t.Errorf("cargo_t = %v, want 64 from the ship", f)
		}
		if at := shipOf(t, got)["cargo_as_of"]; at != "3311-03-14T11:00:00Z" {
			t.Errorf("cargo_as_of = %v, want the time of the hold", at)
		}
	})
	t.Run("a_hold_not_written_yet", func(t *testing.T) {
		got := routeAnswer(t, r, myShip(holdNotWritten), myShipArgs(nil))
		if f := figuresOf(t, got)["cargo_t"]; f != [2]any{0.0, "default"} {
			t.Errorf("cargo_t = %v, want 0 by default", f)
		}
		if at, ok := shipOf(t, got)["cargo_as_of"]; ok {
			t.Errorf("cargo_as_of = %v, want none", at)
		}
	})
	t.Run("a_given_cargo_has_no_time", func(t *testing.T) {
		if at, ok := shipOf(t, routeAnswer(t, r, myShip(), myShipArgs(map[string]any{"cargo_t": 8})))["cargo_as_of"]; ok {
			t.Errorf("cargo_as_of = %v, want none", at)
		}
	})
	t.Run("the_ship", func(t *testing.T) {
		got := routeAnswer(t, r, myShip(justBoughtADrive), myShipArgs(map[string]any{"drive": "5A", "optimal_mass_t": 1000, "cargo_t": 0}))
		want := map[string]any{"id": float64(shipNo), "type": "Example Hauler", "loadout_as_of": "3311-03-14T10:00:00Z",
			"modules_changed_at": "3311-03-14T11:30:00Z", "fuel_scoop_fitted": true}
		if s := shipOf(t, got); !reflect.DeepEqual(s, want) {
			t.Errorf("ship = %v, want %v", s, want)
		}
		if got["drive"] != "5A" {
			t.Errorf("drive = %v, want 5A", got["drive"])
		}
	})
	t.Run("no_ship_read", func(t *testing.T) {
		if s, ok := routeAnswer(t, r, myShip(), typedRouteArgs(nil))["ship"]; ok {
			t.Errorf("ship = %v, want none", s)
		}
	})
}

// The warnings of contract 5, by the words they start with.
const (
	warnFullTank  = "The route starts with a full main tank"
	warnNoScoop   = "The ship has no fuel scoop"
	warnModules   = "A module changed after the game last wrote the loadout"
	warnHold      = "The cargo is counted as none"
	warnOneSource = "The most fuel this drive burns in a jump rests on one source"
)

// TestRouteWarnings is T6: each warning comes with its cause and with no
// other.
func TestRouteWarnings(t *testing.T) {
	running, found := stillPlotting(solSystem, maiaSystem), foundRoute(0, 25)
	noScoop := func(s *search.PlayerShip) { s.FuelScoop = ptr(false) }
	unknownScoop := func(s *search.PlayerShip) { s.FuelScoop = nil }
	unknownHold := func(s *search.PlayerShip) { s.Hold = search.PlayerHold{Reason: search.ReasonNotWrittenYet} }
	stored := func(s *search.PlayerShip) {
		s.Standing, s.Hold = search.ShipStored, search.PlayerHold{Reason: search.ReasonShipNotFlown}
	}
	class8 := func(s *search.PlayerShip) {
		drive := drive8A
		s.Drive.Drive, s.MaxFuelPerJump, s.MaxFuelFromTable = &drive, figure(20.4), true
	}
	class8Rolled := func(s *search.PlayerShip) { class8(s); s.MaxFuelFromTable = false }
	moduleChanged := func(s *search.PlayerShip) { s.ModulesChangedAt = fixedNow.Add(-time.Minute) }
	for _, c := range []struct {
		name  string
		route search.Route
		ship  search.PlayerShip
		args  map[string]any
		want  []string
	}{
		{"none", running, myShip(), myShipArgs(nil), nil},
		{"a_complete_route", found, myShip(), myShipArgs(nil), []string{warnFullTank}},
		{"a_complete_route_by_plot_id", found, myShip(), map[string]any{"plot_id": plotID}, []string{warnFullTank}},
		{"still_plotting_by_plot_id", running, myShip(noScoop), map[string]any{"plot_id": plotID}, nil},
		{"no_fuel_scoop", running, myShip(noScoop), myShipArgs(nil), []string{warnNoScoop}},
		{"an_unknown_fuel_scoop", running, myShip(unknownScoop), myShipArgs(nil), nil},
		{"a_module_changed", running, myShip(moduleChanged), myShipArgs(nil), []string{warnModules}},
		{"a_hold_not_known", running, myShip(unknownHold), myShipArgs(nil), []string{warnHold}},
		{"a_hold_not_known_and_cargo_given", running, myShip(unknownHold), myShipArgs(map[string]any{"cargo_t": 0}), nil},
		{"the_hold_of_a_stored_ship", running, myShip(stored), myShipArgs(map[string]any{"ship_id": shipNo}), nil},
		{"a_class_8_drive_of_the_ship", running, myShip(class8), myShipArgs(nil), []string{warnOneSource}},
		{"a_class_8_drive_with_a_figure_of_its_own", running, myShip(class8Rolled), myShipArgs(nil), nil},
		{"a_class_8_drive_named", running, myShip(), typedRouteArgs(map[string]any{"drive": "8A"}), []string{warnOneSource}},
		{"a_class_8_drive_named_and_its_fuel_given", running, myShip(), typedRouteArgs(map[string]any{"drive": "8A", "max_fuel_per_jump_t": 20}), nil},
		{"all_of_them", found, myShip(noScoop, moduleChanged, unknownHold, class8), myShipArgs(nil),
			[]string{warnFullTank, warnNoScoop, warnModules, warnHold, warnOneSource}},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := routeAnswer(t, c.route, c.ship, c.args)
			warnings, present := got["warnings"].([]any)
			if present != (len(c.want) > 0) || len(warnings) != len(c.want) {
				t.Fatalf("warnings = %v, want %d", got["warnings"], len(c.want))
			}
			for i, w := range warnings {
				if !strings.HasPrefix(w.(string), c.want[i]) {
					t.Errorf("warning %d = %q, want %q", i, w, c.want[i])
				}
			}
			if ship, ok := got["ship"].(map[string]any); ok {
				if _, has := ship["fuel_scoop_fitted"]; has != (c.ship.FuelScoop != nil) {
					t.Errorf("fuel_scoop_fitted is there: %t, want %t", has, !has)
				}
			}
		})
	}
}

func keysOf(m map[string]any) []string { return slices.Sorted(maps.Keys(m)) }

// TestRouteAnswersByStatus is T7: what an answer holds while the route is
// plotted, and what one by plot_id leaves out.
func TestRouteAnswersByStatus(t *testing.T) {
	found := []string{"boosted_jumps", "fuel_used_t", "injected_jumps", "jumps", "page", "plotted_at", "refuel_stops", "stops", "stops_total", "warnings"}
	askedFor := []string{"distance_ly", "figures", "from_system", "full_tank_jump_range_ly", "max_jump_range_ly", "min_jumps", "settings", "to_system", "use_neutron_stars"}
	always := []string{"data_source", "plot_id", "status"}
	sorted := func(sets ...[]string) []string { return slices.Sorted(slices.Values(slices.Concat(sets...))) }
	for _, c := range []struct {
		name  string
		route search.Route
		args  map[string]any
		want  []string
	}{
		{"a_new_route_still_plotting", stillPlotting(solSystem, maiaSystem), myShipArgs(nil), sorted(always, askedFor, []string{"hint", "drive", "ship"})},
		{"a_new_route_complete", foundRoute(0, 25), myShipArgs(nil), sorted(always, askedFor, found, []string{"drive", "ship"})},
		{"by_plot_id_still_plotting", search.Route{Status: search.RouteStillPlotting, PlotID: plotID}, map[string]any{"plot_id": plotID}, sorted(always, []string{"hint"})},
		{"by_plot_id_complete", foundRoute(0, 25), map[string]any{"plot_id": plotID}, sorted(always, askedFor, found)},
	} {
		t.Run(c.name, func(t *testing.T) {
			got := routeAnswer(t, c.route, myShip(), c.args)
			if keys := keysOf(got); !slices.Equal(keys, c.want) {
				t.Errorf("the answer holds\n%v\nwant\n%v", keys, c.want)
			}
			if got["plot_id"] != plotID || got["status"] != string(c.route.Status) {
				t.Errorf("status and plot_id = %v, %v", got["status"], got["plot_id"])
			}
			if hint, ok := got["hint"].(string); ok {
				holdsAll(t, hint, "plot_id alone", "waits for the route too", "Another route can be asked for once this one is done")
			}
		})
	}
	t.Run("the_figures_of_a_collected_route", func(t *testing.T) {
		got := routeAnswer(t, foundRoute(0, 25), myShip(), map[string]any{"plot_id": plotID})
		for name, f := range figuresOf(t, got) {
			if f[1] != nil {
				t.Errorf("%s is said to be from %v", name, f[1])
			}
		}
		if mass := figuresOf(t, got)["unladen_mass_t"][0]; mass != 400.0 {
			t.Errorf("unladen_mass_t = %v, want 400", mass)
		}
		for name, want := range map[string]any{
			"from_system": "Sol", "to_system": "Maia", "distance_ly": 383.31, "min_jumps": 7.0, "max_jump_range_ly": 62.35,
			"full_tank_jump_range_ly": 52.86, "use_neutron_stars": true, "jumps": 7.0, "boosted_jumps": 1.0, "injected_jumps": 0.0,
			"refuel_stops": 3.0, "fuel_used_t": 25.85, "plotted_at": "2026-12-26T21:51:52Z",
			"settings": map[string]any{"refuel_every_scoopable_star": false, "min_fuel_left_t": 0.0, "fsd_injections": "none",
				"already_supercharged": false, "ignore_secondary_stars": false, "route_style": "beam"},
		} {
			if !reflect.DeepEqual(got[name], want) {
				t.Errorf("%s = %v, want %v", name, got[name], want)
			}
		}
	})
	t.Run("the_grade_of_injections", func(t *testing.T) {
		r := foundRoute(0, 25)
		r.Settings.Injections, r.Settings.InjectionGrade = search.InjectionsAlways, search.GradeStandard
		settings := routeAnswer(t, r, myShip(), map[string]any{"plot_id": plotID})["settings"].(map[string]any)
		if settings["fsd_injections"] != "always" || settings["fsd_injection_grade"] != "standard" {
			t.Errorf("settings = %v, want always and standard", settings)
		}
	})
}

// TestRouteStops is T8: the rows of a page and how pages follow each other.
func TestRouteStops(t *testing.T) {
	ask := func(t *testing.T, limit, page int) (map[string]any, []map[string]any) {
		t.Helper()
		f := &fakeSearcher{route: foundRoute(page, limit)}
		res, _, _ := askRoute(t, f, nil, map[string]any{"plot_id": plotID, "limit": limit, "page": page})
		_, got := mcptest.Answer(t, res)
		if want := (search.RoutePlotQuery{PlotID: plotID, Limit: limit, Page: page}); len(f.plotQueries) != 1 || f.plotQueries[0] != want {
			t.Errorf("the plot was asked for by %+v, want once by %+v", f.plotQueries, want)
		}
		list, ok := got["stops"].([]any)
		if !ok {
			t.Fatalf("the answer has no list of stops: %v", got)
		}
		var rows []map[string]any
		for _, r := range list {
			rows = append(rows, r.(map[string]any))
		}
		return got, rows
	}
	t.Run("a_page_in_the_middle", func(t *testing.T) {
		got, rows := ask(t, 3, 1)
		var jumps []any
		for _, r := range rows {
			jumps = append(jumps, r["jump"])
		}
		if !reflect.DeepEqual(jumps, []any{3.0, 4.0, 5.0}) {
			t.Errorf("the page holds the stops %v, want 3, 4 and 5", jumps)
		}
		if got["stops_total"] != 8.0 || got["page"] != 1.0 || got["next_page"] != 2.0 {
			t.Errorf("stops_total, page, next_page = %v, %v, %v; want 8, 1, 2", got["stops_total"], got["page"], got["next_page"])
		}
	})
	t.Run("the_last_page", func(t *testing.T) {
		got, rows := ask(t, 3, 2)
		if next, ok := got["next_page"]; ok || len(rows) != 2 {
			t.Errorf("next_page = %v with %d stops, want none and 2", next, len(rows))
		}
	})
	t.Run("a_page_past_the_end", func(t *testing.T) {
		got, rows := ask(t, 3, 9)
		if next, ok := got["next_page"]; ok || len(rows) != 0 || got["jumps"] != 7.0 {
			t.Errorf("next_page = %v with %d stops and %v jumps, want none, 0 and 7", next, len(rows), got["jumps"])
		}
	})
	t.Run("the_rows", func(t *testing.T) {
		_, rows := ask(t, 25, 0)
		for i, want := range map[int]map[string]any{
			0: {"jump": 0.0, "system": "Sol", "to_destination_ly": 383.31, "fuel_left_t": 32.0},
			1: {"jump": 1.0, "system": "Example Stop 1", "jump_ly": 51.77, "to_destination_ly": 333.31, "fuel_used_t": 4.94,
				"fuel_left_t": 32.0, "scoopable": true, "refuel_here": true},
			6: {"jump": 6.0, "system": "Example Stop 6", "jump_ly": 51.77, "to_destination_ly": 83.31, "fuel_used_t": 4.94,
				"fuel_left_t": 32.0, "scoopable": false, "supercharge_here": true},
			7: {"jump": 7.0, "system": "Maia", "jump_ly": 51.77, "to_destination_ly": 0.0, "fuel_used_t": 4.94, "fuel_left_t": 32.0},
		} {
			if !reflect.DeepEqual(rows[i], want) {
				t.Errorf("stop %d = %v\nwant     %v", i, rows[i], want)
			}
		}
	})
}

// TestRouteErrorsStayOutOfTheLog is T9: whatever the error of a call says, no
// system, figure or plot id of the call reaches the log, whether the call named
// its start or not.
func TestRouteErrorsStayOutOfTheLog(t *testing.T) {
	const quoted = "Example Secret 1234.5 PLOT-0001"
	detail := errors.New("https://example.invalid/" + quoted)
	contract := &search.SourceContractError{Source: "spansh", Detail: quoted, Err: detail}
	unavailable := &search.SourceUnavailableError{Source: "spansh", RetryLater: true, Err: detail}
	ofAPlot := func(err error) error { return &search.PlotError{PlotID: plotID, Err: err} }
	for _, c := range []struct {
		name string
		err  error
		log  string // what the log says all the same, "" for nothing
	}{
		{"a_contract_breach", contract, "broke its contract"},
		{"a_contract_breach_of_a_plot", ofAPlot(contract), "broke its contract"},
		{"an_unexpected_error", detail, "unexpected error"},
		{"an_unexpected_error_of_a_plot", ofAPlot(detail), "unexpected error"},
		{"no_answer", unavailable, ""},
		{"no_answer_of_a_plot", ofAPlot(unavailable), ""},
		{"no_route", ofAPlot(&search.NoRouteError{From: quoted, To: quoted, Reason: quoted}), ""},
		{"no_such_plot", ofAPlot(search.ErrNoSuchPlot), ""},
		{"a_lost_start", &search.RouteStartError{Problem: search.StartLost, Err: detail}, "lost"},
		{"a_refused_start", &search.RouteStartError{Problem: search.StartRefused, Status: 400, Err: detail}, "HTTP status 400"},
		{"a_start_that_never_left", &search.RouteStartError{Problem: search.StartNeverLeft, Err: detail}, "never_left"},
		{"another_route", &search.RouteBusyError{Reason: search.BusyRunning, PlotID: plotID, From: quoted, To: quoted}, ""},
		{"an_unknown_system", &search.UnknownSystemError{Field: "To", Name: quoted, Candidates: []string{quoted}}, ""},
		{"the_same_system", &search.SameSystemError{Name: quoted}, ""},
		{"too_much_least_fuel", &search.MinFuelError{MinFuelLeft: 1234, MainTank: 1234.5}, ""},
	} {
		for label, args := range map[string]map[string]any{
			"named_start":        typedRouteArgs(map[string]any{"from_system": "Example Secret"}),
			"the_players_system": typedRouteArgs(nil),
			"by_plot_id":         {"plot_id": plotID},
		} {
			t.Run(c.name+"/"+label, func(t *testing.T) {
				res, _, logs := askRoute(t, &fakeSearcher{err: c.err}, nil, args)
				errorResultText(t, res)
				logHoldsNone(t, logs, "Example Secret", "1234", plotID, "1821", "Maia", playerHome)
				calls := logs.ToolCalls(t)
				if len(calls) != 1 || calls[0]["outcome"] != "error" {
					t.Fatalf("log lines = %v, want one of an error", calls)
				}
				logged, _ := calls[0]["error"].(string)
				if (logged != "") != (c.log != "") || !strings.Contains(logged, c.log) {
					t.Errorf("the log says %q, want %q", logged, c.log)
				}
			})
		}
	}
}

// TestRouteErrorWording checks what each failure of contract 4 tells the
// player to do, and that a text about a plot holds its id.
func TestRouteErrorWording(t *testing.T) {
	const nothing = "nothing is being plotted"
	ofAPlot := func(err error) error { return &search.PlotError{PlotID: plotID, Err: err} }
	busy := func(reason search.RouteBusyReason, id string) error {
		return &search.RouteBusyError{Reason: reason, PlotID: id, From: "Example A", To: "Example B"}
	}
	for _, c := range []struct {
		name     string
		err      error
		wants    []string
		unwanted []string
	}{
		{"another_runs", busy(search.BusyRunning, plotID), []string{`from "Example A" to "Example B"`, `plot_id "PLOT-0001"`, "Collect that one first"}, nil},
		{"another_runs_of_unknown_ends", &search.RouteBusyError{Reason: search.BusyRunning, PlotID: plotID}, []string{"Another route is still being plotted", plotID}, []string{`""`}},
		{"a_start_without_an_id", busy(search.BusyStarting, ""), []string{"has no plot_id yet", "in a few seconds"}, nil},
		{"another_start_lost", busy(search.BusyLost, ""), []string{`from "Example A" to "Example B"`, "was lost", "gives the same plot", "five minutes"}, nil},
		{"the_start_lost", &search.RouteStartError{Problem: search.StartLost}, []string{"may be plotting it", "Make the same call again, which gives the same plot"}, []string{nothing}},
		{"the_start_never_left", &search.RouteStartError{Problem: search.StartNeverLeft}, []string{"could not be reached", nothing}, nil},
		{"the_start_refused", &search.RouteStartError{Problem: search.StartRefused, Status: 400}, []string{"HTTP status 400", nothing}, []string{"format"}},
		{"the_start_limited", &search.RouteStartError{Problem: search.StartRefused, Status: 429, RetryLater: true}, []string{"429", "limiting requests", nothing, "shortly"}, []string{"format"}},
		{"no_such_plot", ofAPlot(search.ErrNoSuchPlot), []string{plotID, "Check the id", "ask for the route again"}, nil},
		{"no_answer_on_a_plot", ofAPlot(&search.SourceUnavailableError{RetryLater: true}), []string{plotID, "stays good", "shortly"}, nil},
		{"too_large_an_answer", ofAPlot(&search.SourceUnavailableError{}), []string{plotID, "too large"}, []string{"shortly"}},
		{"no_route", ofAPlot(&search.NoRouteError{From: "Example A", To: "Example B", Reason: "Could not generate route"}),
			[]string{plotID, `from "Example A" to "Example B"`, `"Could not generate route"`, "another route_style", "longer jump range"}, nil},
		{"no_route_and_no_more_known", ofAPlot(&search.NoRouteError{}), []string{plotID, "Spansh found no route. "}, []string{`""`, "reason"}},
		{"an_ended_plot_too_large", ofAPlot(&search.UnreadablePlotError{Err: &search.SourceUnavailableError{}}), []string{plotID, "too large"}, []string{"shortly"}},
		{"an_ended_plot_that_breaks_its_contract", ofAPlot(&search.UnreadablePlotError{Err: &search.SourceContractError{Detail: "secret"}}), []string{plotID, "does not match the search"}, []string{"secret"}},
		{"a_broken_contract", ofAPlot(&search.SourceContractError{Detail: "secret"}), []string{plotID, "does not match the search"}, []string{"secret"}},
		{"another_error_on_a_plot", ofAPlot(errors.New("secret")), []string{plotID, "stays good"}, []string{"secret"}},
		{"the_lookup_not_answered", &search.SourceUnavailableError{RetryLater: true}, []string{"no route was asked for", "shortly"}, nil},
		{"the_lookup_too_large", &search.SourceUnavailableError{}, []string{"no route was asked for", "too large"}, []string{"shortly"}},
		{"the_least_fuel", &search.MinFuelError{MinFuelLeft: 32, MainTank: 32}, []string{"min_fuel_left_t is 32", "holds 32 t"}, []string{"schema"}},
		{"the_same_system", &search.SameSystemError{Name: "Example A"}, []string{"from_system and to_system", `"Example A"`}, nil},
		{"an_unknown_system", &search.UnknownSystemError{Field: "To", Name: "Maya", Candidates: []string{"Maia"}}, []string{
			`No system is named exactly "Maya". Spansh offered these names instead: "Maia". If one of them is the system the user meant, call again with it as to_system`}, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			text := routeRefusal(t, &fakeSearcher{err: c.err}, nil, typedRouteArgs(map[string]any{"from_system": "Sol"}))
			holdsAll(t, text, c.wants...)
			holdsNone(t, text, c.unwanted...)
		})
	}
	t.Run("the_same_system_from_the_players", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{err: &search.SameSystemError{Name: playerHome}}, nil, typedRouteArgs(nil))
		holdsAll(t, text, "The player is in \""+playerHome+"\" already", "game's journal")
	})
	t.Run("a_plot_id_that_is_none", func(t *testing.T) {
		text := routeRefusal(t, &fakeSearcher{}, nil, map[string]any{"plot_id": "a/b?c"})
		holdsAll(t, text, "plot_id", `"a/b?c"`, "cannot be the id of a route")
	})
}

// testRouteSchemaComesFromDomain is TestSchemaComesFromDomain for plan_route.
func testRouteSchemaComesFromDomain(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	schema := viewOf(t, listedToolNamed(t, cs, planRoute).InputSchema)
	if len(schema.Required) != 0 {
		t.Errorf("required = %v, want none", schema.Required)
	}
	for name, want := range map[string][]any{
		"route_style":         anyStrings(search.AllRouteStyles()),
		"fsd_injections":      anyStrings(search.AllFSDInjections()),
		"fsd_injection_grade": anyStrings(search.AllInjectionGrades()),
	} {
		if got := schema.Properties[name].Enum; !reflect.DeepEqual(got, want) {
			t.Errorf("%s offers %v, want %v", name, got, want)
		}
	}
	inf := math.Inf(1)
	limits := map[string][2]float64{
		"max_jump_range_ly": {search.MinJumpRangeLY, search.MaxJumpRangeLY}, "optimal_mass_t": {search.MinOptimalMassT, search.MaxOptimalMassT},
		"unladen_mass_t": {search.MinUnladenMassT, search.MaxUnladenMassT}, "fuel_capacity_t": {search.MinMainTankT, search.MaxMainTankT},
		"max_fuel_per_jump_t": {search.MinFuelPerJumpT, search.MaxFuelPerJumpT}, "fuel_power": {search.MinFuelPower, search.MaxFuelPower},
		"fuel_multiplier": {search.MinFuelMultiplier, search.MaxFuelMultiplier}, "guardian_booster_ly": {search.MinBoosterBonusLY, search.MaxBoosterBonusLY},
		"neutron_boost_factor": {search.MinNeutronFactor, search.MaxNeutronFactor}, "cargo_t": {search.MinCargoT, search.MaxCargoT},
		"min_fuel_left_t": {0, inf}, "ship_id": {0, inf}, "limit": {1, search.MaxRouteStops}, "page": {0, inf},
	}
	defaults := map[string]any{"limit": float64(search.DefaultRouteStops), "page": 0.0}
	for name, p := range schema.Properties {
		// Only the two paging arguments have a default: any other would reach
		// the handler as if the call had given it.
		if p.Default != defaults[name] {
			t.Errorf("%s has the default %v, want %v", name, p.Default, defaults[name])
		}
		least, most := math.Inf(-1), inf
		if p.Minimum != nil {
			least = *p.Minimum
		}
		if p.Maximum != nil {
			most = *p.Maximum
		}
		want, limited := limits[name]
		if !limited {
			want = [2]float64{math.Inf(-1), inf}
		}
		if [2]float64{least, most} != want {
			t.Errorf("%s goes from %v to %v, want %v", name, least, most, want)
		}
	}
	if n := len(schema.Properties); n != 25 {
		t.Errorf("the tool has %d arguments, want 25", n)
	}
}

// testRouteDescriptionRules is TestDescriptionRules for plan_route.
func testRouteDescriptionRules(t *testing.T) {
	f := &fakeSearcher{route: stillPlotting(solSystem, maiaSystem)}
	cs, _ := connectWithAll(t, f, fixedNow, searchtools.Journal{
		System: atHome().system, Ship: (&fakeShip{ship: myShip()}).read, DirFlag: journalDirFlag,
	})
	d := listedToolNamed(t, cs, planRoute).Description
	if len(d) >= 4000 {
		t.Errorf("description is %d bytes, want under 4000", len(d))
	}
	if !strings.HasPrefix(d, "Plots a real route between two Elite Dangerous star systems, jump by jump") {
		t.Errorf("description does not start with what the tool does: %q", d)
	}
	body, examples, ok := strings.Cut(d, "\nExample: ")
	if !ok || !strings.HasSuffix(body, ".") {
		t.Fatalf("description does not end with example calls after a full stop: %q", d)
	}
	holdsAll(t, body,
		"no value is assumed: when the user has not said which they want, ask them",
		"into the jets of neutron stars", "can damage the ship's modules",
		"call again with plot_id alone", "One route is plotted at a time", "a call for another is refused with the plot_id of the first",
		"need not be the shortest there is", "starts with a full fuel tank", "nothing that names the player or the ship",
		"use system_distance", "plotted_route")
	// What nothing says of the game or of Spansh is not claimed.
	holdsNone(t, strings.ToLower(d), "shortest route", "fastest", "wear", "scoop is required")

	lines := strings.Split(examples, "\nExample: ")
	if len(lines) != 2 {
		t.Fatalf("description has %d examples, want 2: %q", len(lines), examples)
	}
	for i, line := range lines {
		var args map[string]any
		if err := json.Unmarshal([]byte(line), &args); err != nil {
			t.Fatalf("example %d is not a JSON object: %v: %q", i, err, line)
		}
		if _, ok := args["use_neutron_stars"].(bool); !ok {
			t.Errorf("example %d does not say whether to use neutron stars: %q", i, line)
		}
		mcptest.Answer(t, callTool(t, cs, planRoute, args))
	}
}

// testRouteLargestAnswerFitsBudget is TestLargestAnswerFitsBudget for
// plan_route: the most stops of the longest names, every mark on each, every
// warning, and every property a new route from the player's system can have.
func testRouteLargestAnswerFitsBudget(t *testing.T) {
	long := strings.Repeat("W", 60)
	sys := search.System{ID: math.MaxUint64, Name: long}
	r := foundRoute(0, search.MaxRouteStops)
	r.PlotID = strings.Repeat("W", search.MaxPlotIDChars)
	r.From, r.To, r.LY, r.MinJumps = sys, sys, 99999.99, 999999
	r.Settings = search.RouteSettings{UseNeutronStars: false, MinFuelLeft: 99999, Injections: search.InjectionsWhenRequired,
		InjectionGrade: search.GradeStandard, Style: search.StylePessimistic}
	r.Jumps, r.BoostedJumps, r.InjectedJumps, r.RefuelStops, r.FuelUsed, r.StopsTotal = 999999, 999999, 999999, 999999, 999999.99, 1000000
	r.Stops = nil
	for i := range search.MaxRouteStops {
		r.Stops = append(r.Stops, search.RouteStop{
			Jump: 100000 + i, System: sys, JumpLY: 1234.56, FuelUsed: 1234.56, FuelLeft: 1234.56, ToDestinationLY: 12345.67,
			Scoopable: ptr(false), Refuel: true, Supercharge: true, Inject: true,
		})
	}
	drive := drive8A
	ship := myShip(func(s *search.PlayerShip) {
		s.TypeName, s.ID, s.ModulesChangedAt, s.FuelScoop = long, ptr(uint64(math.MaxUint64)), fixedNow, ptr(false)
		s.Drive.Drive, s.MaxFuelPerJump, s.MaxFuelFromTable = &drive, figure(20.4), true
		s.Hold = search.PlayerHold{Reason: search.ReasonNotWrittenYet}
	})
	res, _, _ := askRoute(t, &fakeSearcher{route: r}, &fakeShip{ship: ship}, myShipArgs(map[string]any{
		"from_system": nil, "limit": search.MaxRouteStops, "max_jump_range_ly": 33.333333,
	}))
	text, got := mcptest.Answer(t, res)
	stops, _ := got["stops"].([]any)
	warnings, _ := got["warnings"].([]any)
	if len(stops) != search.MaxRouteStops || len(warnings) != 5 {
		t.Fatalf("the answer has %d stops and %d warnings, want %d and 5", len(stops), len(warnings), search.MaxRouteStops)
	}
	for _, key := range []string{"from_is_player_location", "ship", "figures", "next_page"} {
		if _, ok := got[key]; !ok {
			t.Fatalf("the answer has no %s", key)
		}
	}
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}
