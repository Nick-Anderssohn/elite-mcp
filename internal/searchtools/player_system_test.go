package searchtools_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"net/url"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/Nick-Anderssohn/elite-mcp/internal/search"
	"github.com/Nick-Anderssohn/elite-mcp/internal/searchtools"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The tests of a search that names no system: it starts from the system the
// player is in, which the function handed to Register gives. Every name here
// is made up.

// playerHome is the made-up system the fake player is in.
const playerHome = "Example Home"

// seenAgo is how long before fixedNow the fake journal placed the player
// there.
const seenAgo = 90 * time.Second

// The three properties an answer that started from the player's system holds.
const (
	locationSeenAt = "player_location_seen_at"
	locationAge    = "player_location_age_seconds"
)

// isPlayerLocation is the property that says the starting system is the
// player's, for the named tool.
func isPlayerLocation(tool string) string {
	switch tool {
	case systemDistance, planRoute:
		return "from_is_player_location"
	case systemFactions:
		return "system_is_player_location"
	}
	return "reference_is_player_location"
}

// startOut is the property of the answer that names the system the named
// tool started from.
func startOut(tool string) string {
	switch tool {
	case systemDistance, planRoute:
		return "from_system"
	case systemFactions:
		return "system"
	}
	return "reference_system"
}

// fakePlayer is a PlayerSystem that counts its calls and gives cur, or err.
type fakePlayer struct {
	mu    sync.Mutex
	calls int
	cur   searchtools.CurrentSystem
	err   error
}

func (p *fakePlayer) system(context.Context) (searchtools.CurrentSystem, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.calls++
	return p.cur, p.err
}

func (p *fakePlayer) callCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.calls
}

// atHome returns a player in playerHome, placed there seenAgo before
// fixedNow.
func atHome() *fakePlayer {
	return &fakePlayer{cur: searchtools.CurrentSystem{Name: playerHome, SeenAt: fixedNow.Add(-seenAgo)}}
}

// answering returns a searcher whose every answer starts from ref and is
// one the tools accept.
func answering(ref string) *fakeSearcher {
	sys := search.System{Name: ref}
	return &fakeSearcher{
		page:       search.StationPage{Reference: sys, Market: &search.MarketFilter{Commodity: "Tritium", Side: search.SideBuy}},
		bodyPage:   search.BodyPage{Reference: sys},
		systemPage: search.SystemPage{Reference: sys},
		starPage:   search.StarPage{Reference: sys},
		distance:   search.SystemDistance{From: sys, To: search.System{Name: "Colonia", X: 3}, LY: 3},
		factions:   search.SystemFactions{System: sys},
		market:     search.StationMarket{Reference: sys},
		route:      stillPlotting(sys, maiaSystem),
	}
}

// startsOf returns the starting system of every query f was given, of any
// kind.
func (f *fakeSearcher) startsOf() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []string
	for _, q := range f.queries {
		out = append(out, q.ReferenceSystem)
	}
	for _, q := range f.bodyQueries {
		out = append(out, q.ReferenceSystem)
	}
	for _, q := range f.sysQueries {
		out = append(out, q.ReferenceSystem)
	}
	for _, q := range f.starQueries {
		out = append(out, q.ReferenceSystem)
	}
	for _, q := range f.distQueries {
		out = append(out, q.From)
	}
	out = append(out, f.factionsAsked...)
	for _, q := range f.marketQueries {
		out = append(out, q.ReferenceSystem)
	}
	for _, q := range f.routeQueries {
		out = append(out, q.From)
	}
	return out
}

// noSystemArgs are, for each of the ten tools, a call that names no
// starting system and that the tool otherwise accepts.
var noSystemArgs = map[string]map[string]any{
	findStations:         {},
	findCommodityMarkets: {"commodity": "Tritium", "intent": "buy"},
	stationMarket:        {"station_name": "Example Station"},
	findShipsAndModules:  {"ships": []string{"Anaconda"}},
	findBodies:           {},
	findSystems:          {},
	findStars:            {},
	systemDistance:       {"to_system": "Colonia"},
	systemFactions:       {},
	planRoute:            typedRouteArgs(nil),
}

// argsFor returns the arguments of a call to tool that names no starting
// system, with extra added.
func argsFor(tool string, extra map[string]any) map[string]any {
	args := maps.Clone(noSystemArgs[tool])
	maps.Copy(args, extra)
	return args
}

// namedArgs returns the arguments of a call to tool that names system as
// its starting system.
func namedArgs(tool, system string) map[string]any {
	return argsFor(tool, map[string]any{startProp(tool): system})
}

// TestTheStartingSystemIsOptional checks that no tool's input schema
// requires its starting system, and that each still has the property.
func TestTheStartingSystemIsOptional(t *testing.T) {
	cs, _ := connect(t, &fakeSearcher{}, fixedNow)
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			in := viewOf(t, listedToolNamed(t, cs, name).InputSchema)
			if slices.Contains(in.Required, startProp(name)) {
				t.Errorf("%s is required: %v", startProp(name), in.Required)
			}
			if _, ok := in.Properties[startProp(name)]; !ok {
				t.Errorf("the schema has no property %s", startProp(name))
			}
		})
	}
}

// TestToSystemIsStillRequired checks that system_distance still requires
// to_system, and that a call without it is refused before any search.
func TestToSystemIsStillRequired(t *testing.T) {
	f := answering(playerHome)
	player := atHome()
	cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
	in := viewOf(t, listedToolNamed(t, cs, systemDistance).InputSchema)
	if !slices.Contains(in.Required, "to_system") {
		t.Errorf("to_system is not required: %v", in.Required)
	}
	res := callTool(t, cs, systemDistance, map[string]any{})
	if !res.IsError {
		t.Errorf("a call without to_system was answered: %s", mcptest.OnlyText(t, res))
	}
	if got := f.startsOf(); len(got) != 0 {
		t.Errorf("the searcher was asked %v, want nothing", got)
	}
}

// TestRefusedArgumentsReadNoJournal checks that a call the domain refuses on
// its own arguments is refused in the domain's words before the player's
// system is asked for, with and without a starting system, for each search
// that has a rule its schema cannot hold: a name of only spaces, a docking
// access in a search that leaves every fleet carrier out, a price limit of the
// other intent or with no ship to hold for, independent beside another
// allegiance, a class of a star of only spaces, or a least above the most of
// its pair, or an order with no direction. A call the searches' own rules of updated_after refuse is refused
// as early; TestUpdatedAfterInEveryTool holds it in all six.
// find_commodity_markets and find_systems have their own tests of their other
// rules.
func TestRefusedArgumentsReadNoJournal(t *testing.T) {
	empty := func(arg string) string {
		return "The argument " + arg + ` has the value "  ", which is empty, and a value is required. Give it a value and call again.`
	}
	for _, c := range []struct {
		name, tool string
		args       map[string]any
		want       string
	}{
		{"a_ship_of_only_spaces", findShipsAndModules, map[string]any{"ships": []string{"  "}}, empty("ships")},
		{"a_module_of_only_spaces", findShipsAndModules, map[string]any{"modules": []map[string]any{{"name": "  "}}}, empty("modules.name")},
		{"a_subtype_of_only_spaces", findBodies, map[string]any{"subtypes": []string{"  "}}, empty("subtypes")},
		{"a_destination_of_only_spaces", systemDistance, map[string]any{"to_system": "  "}, empty("to_system")},
		{"a_station_name_of_only_spaces", stationMarket, map[string]any{"station_name": "  "}, empty("station_name")},
		// The station searches' own rules of updated_after come before the
		// domain's.
		{"an_updated_after_in_the_future", findStations, map[string]any{"updated_after": "3311-03-15"}, updatedAfterLater("3311-03-15")},
		{"an_updated_after_that_is_no_time", findStations, map[string]any{"updated_after": "soon"}, updatedAfterNotATime("soon")},
		{"a_market_updated_after_in_the_future", findCommodityMarkets,
			map[string]any{"commodity": "Tritium", "intent": "buy", "updated_after": "3311-03-15"}, updatedAfterLater("3311-03-15")},
		{"a_market_updated_after_that_is_no_time", findCommodityMarkets,
			map[string]any{"commodity": "Tritium", "intent": "buy", "updated_after": "soon"}, updatedAfterNotATime("soon")},
		{"a_ship_updated_after_in_the_future", findShipsAndModules,
			map[string]any{"ships": []string{"Anaconda"}, "updated_after": "3311-03-15"}, updatedAfterLater("3311-03-15")},
		{"a_ship_updated_after_that_is_no_time", findShipsAndModules,
			map[string]any{"ships": []string{"Anaconda"}, "updated_after": "soon"}, updatedAfterNotATime("soon")},
		{"carrier_access_without_carriers_in_find_stations", findStations,
			map[string]any{"carrier_docking_access": []string{"all"}}, carrierAccessRefusal("all")},
		{"carrier_access_without_carriers_in_find_commodity_markets", findCommodityMarkets,
			map[string]any{"commodity": "Tritium", "intent": "buy", "carrier_docking_access": []string{"unknown", "all"}}, carrierAccessRefusal("unknown")},
		{"carrier_access_without_carriers_in_find_ships_and_modules", findShipsAndModules,
			map[string]any{"ships": []string{"Anaconda"}, "include_fleet_carriers": false, "carrier_docking_access": []string{"squadron_friends"}},
			carrierAccessRefusal("squadron_friends")},
		{"a_price_for_the_other_side", findCommodityMarkets,
			map[string]any{"commodity": "Tritium", "intent": "sell", "max_price_cr": 50000}, wrongPriceRefusal("max_price_cr", "50000", "min_price_cr")},
		{"a_ship_price_without_ships", findShipsAndModules,
			map[string]any{"modules": []map[string]any{{"name": "Fuel Scoop"}}, "max_ship_price_cr": 50000000}, shipPriceRefusal("50000000")},
		{"independent_with_another", findStations,
			map[string]any{"allegiance": []string{"federation", "independent"}}, independentRefusal},
		{"a_system_updated_after_in_the_future", findSystems, map[string]any{"updated_after": "3311-03-15"}, updatedAfterLater("3311-03-15")},
		{"a_spectral_class_of_only_spaces", findStars, map[string]any{"spectral_class": []string{"  "}}, empty("spectral_class")},
		{"a_least_above_a_most", findSystems,
			map[string]any{"min_faction_influence_percent": 70, "max_faction_influence_percent": 10},
			leastAboveMostRefusal("min_faction_influence_percent", "70", "max_faction_influence_percent")},
		{"an_order_without_a_direction", findSystems, map[string]any{"sort_by": "power_undermining"}, noDirectionRefusal("power_undermining")},
	} {
		for label, named := range map[string]string{"naming_no_system": "", "naming_a_system": "Sol"} {
			t.Run(c.name+"/"+label, func(t *testing.T) {
				args := maps.Clone(c.args)
				if named != "" {
					args[startProp(c.tool)] = named
				}
				f, player := answering(playerHome), atHome()
				cs, logs := connectWithPlayer(t, f, fixedNow, player.system)
				if got := errorResultText(t, callTool(t, cs, c.tool, args)); got != c.want {
					t.Errorf("refusal = %q\nwant      %q", got, c.want)
				}
				if n := player.callCount(); n != 0 {
					t.Errorf("the player's system was asked for %d times, want never", n)
				}
				if got := f.startsOf(); len(got) != 0 {
					t.Errorf("the searcher was asked %v, want nothing", got)
				}
				if strings.Contains(logs.String(), "stand-in") {
					t.Errorf("the stand-in reached the log: %s", logs.String())
				}
			})
		}
	}
}

// TestSearchFromThePlayersSystem checks that each tool, called with no
// starting system, searches from the system the function gives, and that
// its answer says so, with when the player was seen there and how long ago.
func TestSearchFromThePlayersSystem(t *testing.T) {
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			f, player := answering(playerHome), atHome()
			cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
			_, got := mcptest.Answer(t, callTool(t, cs, name, argsFor(name, nil)))
			if starts := f.startsOf(); !slices.Equal(starts, []string{playerHome}) {
				t.Errorf("the searcher was asked from %q, want once from %q", starts, playerHome)
			}
			if n := player.callCount(); n != 1 {
				t.Errorf("the player's system was asked for %d times, want once", n)
			}
			checkFromPlayer(t, name, got, fixedNow.Add(-seenAgo), seenAgo)
		})
	}
}

// checkFromPlayer checks that got, the answer of tool, says it started from
// playerHome, the player's system, seen at seenAt, age ago.
func checkFromPlayer(t *testing.T, tool string, got map[string]any, seenAt time.Time, age time.Duration) {
	t.Helper()
	if got[startOut(tool)] != playerHome {
		t.Errorf("%s = %v, want %q", startOut(tool), got[startOut(tool)], playerHome)
	}
	if got[isPlayerLocation(tool)] != true {
		t.Errorf("%s = %v, want true", isPlayerLocation(tool), got[isPlayerLocation(tool)])
	}
	if want := seenAt.UTC().Format(time.RFC3339); got[locationSeenAt] != want {
		t.Errorf("%s = %v, want %s", locationSeenAt, got[locationSeenAt], want)
	}
	if want := float64(age / time.Second); got[locationAge] != want {
		t.Errorf("%s = %v, want %v", locationAge, got[locationAge], want)
	}
}

// TestEmptySystemMeansThePlayersSystem checks that a starting system that is
// empty, or only white space, means the player's system, as one left out
// does.
func TestEmptySystemMeansThePlayersSystem(t *testing.T) {
	for _, name := range allTools {
		for _, c := range []struct{ name, value string }{
			{"empty", ""},
			{"spaces", "   "},
			{"tab_and_newline", "\t\n"},
		} {
			t.Run(name+"/"+c.name, func(t *testing.T) {
				f, player := answering(playerHome), atHome()
				cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
				_, got := mcptest.Answer(t, callTool(t, cs, name, namedArgs(name, c.value)))
				if starts := f.startsOf(); !slices.Equal(starts, []string{playerHome}) {
					t.Errorf("the searcher was asked from %q, want once from %q", starts, playerHome)
				}
				checkFromPlayer(t, name, got, fixedNow.Add(-seenAgo), seenAgo)
			})
		}
	}
}

// TestPlayerLocationAge checks that the age of the player's position is
// measured on the clock Register is given, and is never below zero.
func TestPlayerLocationAge(t *testing.T) {
	t.Run("from_the_clock", func(t *testing.T) {
		now := fixedNow.Add(3 * time.Hour)
		for _, name := range allTools {
			f, player := answering(playerHome), atHome()
			cs, _ := connectWithPlayer(t, f, now, player.system)
			_, got := mcptest.Answer(t, callTool(t, cs, name, argsFor(name, nil)))
			checkFromPlayer(t, name, got, fixedNow.Add(-seenAgo), 3*time.Hour+seenAgo)
		}
	})
	t.Run("never_below_zero", func(t *testing.T) {
		// The journal's time can be a little ahead of the PC's clock.
		ahead := fixedNow.Add(2 * time.Second)
		for _, name := range allTools {
			f := answering(playerHome)
			player := &fakePlayer{cur: searchtools.CurrentSystem{Name: playerHome, SeenAt: ahead}}
			cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
			_, got := mcptest.Answer(t, callTool(t, cs, name, argsFor(name, nil)))
			checkFromPlayer(t, name, got, ahead, 0)
		}
	})
}

// TestNamedSystemNeverAsksForThePlayersSystem checks that a call that names
// its starting system never calls the function, and searches from the name
// as the call gave it.
func TestNamedSystemNeverAsksForThePlayersSystem(t *testing.T) {
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			f, player := answering("Sol"), atHome()
			cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
			for _, named := range []string{"Sol", " Sol "} {
				mcptest.Answer(t, callTool(t, cs, name, namedArgs(name, named)))
			}
			if n := player.callCount(); n != 0 {
				t.Errorf("the player's system was asked for %d times, want never", n)
			}
			if starts := f.startsOf(); !slices.Equal(starts, []string{"Sol", " Sol "}) {
				t.Errorf("the searcher was asked from %q, want the names as given", starts)
			}
		})
	}
}

// TestNamedSearchAnswerIsUnchanged checks that the answer to a call that
// names its starting system holds none of the three properties, and is,
// byte for byte, the answer of a server that cannot give the player's
// system at all.
func TestNamedSearchAnswerIsUnchanged(t *testing.T) {
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			with, _ := connectWithPlayer(t, answering("Sol"), fixedNow, atHome().system)
			without, _ := connect(t, answering("Sol"), fixedNow)
			text, got := mcptest.Answer(t, callTool(t, with, name, namedArgs(name, "Sol")))
			for _, prop := range []string{isPlayerLocation(name), locationSeenAt, locationAge} {
				if _, ok := got[prop]; ok {
					t.Errorf("the answer holds %s: %s", prop, text)
				}
			}
			wantText, _ := mcptest.Answer(t, callTool(t, without, name, namedArgs(name, "Sol")))
			if text != wantText {
				t.Errorf("the answer differs from a server with no player's system:\n got: %s\nwant: %s", text, wantText)
			}
		})
	}
}

// TestReferenceSystemOnlyFromThePlayersSystem checks that
// reference_system_only with no system named keeps the search inside the
// player's system.
func TestReferenceSystemOnlyFromThePlayersSystem(t *testing.T) {
	f, player := answering(playerHome), atHome()
	cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
	mcptest.Answer(t, callTool(t, cs, findStations, map[string]any{"reference_system_only": true}))
	q := f.lastQuery(t)
	if q.ReferenceSystem != playerHome || !q.ReferenceSystemOnly {
		t.Errorf("the query starts from %q with reference_system_only %v, want %q and true", q.ReferenceSystem, q.ReferenceSystemOnly, playerHome)
	}
}

// aPath is a made-up path of a journal folder, which no text may name.
const aPath = `C:\Users\Example\Saved Games\Frontier Developments\Elite Dangerous`

// noSystemCases are the ways the player's system cannot be given: the
// function's error, or no function, and the words that say why.
var noSystemCases = []struct {
	name   string
	player searchtools.PlayerSystem // nil: no function given
	why    []string
}{
	{"no_journal_folder", failing(&searchtools.NoCurrentSystemError{
		Reason: searchtools.NoJournalFolder, Cause: fmt.Errorf("open %s: the folder is missing", aPath),
	}), []string{"could not use a journal folder to read the player's position", "--" + journalDirFlag}},
	{"no_location", failing(&searchtools.NoCurrentSystemError{Reason: searchtools.NoLocation}),
		[]string{"the game's journal files do not say where the player is"}},
	{"could_not_be_read", failing(&searchtools.NoCurrentSystemError{
		Reason: searchtools.CouldNotBeRead, Cause: context.DeadlineExceeded,
	}), []string{"the player's position could not be read just now"}},
	{"no_function_given", nil, []string{"this server was started with no way to read the player's position"}},
}

// failing returns a PlayerSystem that always fails with err.
func failing(err error) searchtools.PlayerSystem {
	return func(context.Context) (searchtools.CurrentSystem, error) {
		return searchtools.CurrentSystem{}, err
	}
}

// TestNoCurrentSystemWording checks the text of each reason the player's
// system cannot be given: it says no system was named, why the server
// cannot supply one, and to ask the user and call again with the system;
// the folder's text names the flag, never a path, and does not say the
// folder was not found.
func TestNoCurrentSystemWording(t *testing.T) {
	for _, c := range noSystemCases {
		t.Run(c.name, func(t *testing.T) {
			for _, name := range allTools {
				cs, _ := connectWithPlayer(t, answering(playerHome), fixedNow, c.player)
				text := errorResultText(t, callTool(t, cs, name, argsFor(name, nil)))
				prop := startProp(name)
				wants := append([]string{
					"No " + prop + " was named",
					"cannot supply the system the player is in",
					"Ask the user which system to start from",
					"call again with it as " + prop,
				}, c.why...)
				for _, want := range wants {
					if !strings.Contains(text, want) {
						t.Errorf("%s: the text lacks %q: %s", name, want, text)
					}
				}
				for _, unwanted := range []string{aPath, "Example", "not found", "missing"} {
					if strings.Contains(text, unwanted) {
						t.Errorf("%s: the text says %q: %s", name, unwanted, text)
					}
				}
				if c.name != "no_journal_folder" && strings.Contains(text, "--"+journalDirFlag) {
					t.Errorf("%s: the text names the flag, which only a folder problem does: %s", name, text)
				}
			}
		})
	}
	t.Run("any_other_error", func(t *testing.T) {
		cs, _ := connectWithPlayer(t, answering(playerHome), fixedNow, failing(errors.New("some failure")))
		text := errorResultText(t, callTool(t, cs, findStations, argsFor(findStations, nil)))
		if !strings.Contains(text, "the player's position could not be read just now") {
			t.Errorf("an error that is not a NoCurrentSystemError is not worded as one that could not be read: %s", text)
		}
	})
	t.Run("a_blank_name", func(t *testing.T) {
		player := &fakePlayer{cur: searchtools.CurrentSystem{Name: "  ", SeenAt: fixedNow}}
		cs, _ := connectWithPlayer(t, answering(playerHome), fixedNow, player.system)
		text := errorResultText(t, callTool(t, cs, findStations, argsFor(findStations, nil)))
		if !strings.Contains(text, "the game's journal files do not say where the player is") {
			t.Errorf("a blank name is not worded as no location: %s", text)
		}
	})
}

// TestNoSearchRunsWithoutASystem checks that when the player's system cannot
// be given, no tool searches, and the call is logged as an error.
func TestNoSearchRunsWithoutASystem(t *testing.T) {
	for _, c := range noSystemCases {
		t.Run(c.name, func(t *testing.T) {
			for _, name := range allTools {
				f := answering(playerHome)
				cs, logs := connectWithPlayer(t, f, fixedNow, c.player)
				errorResultText(t, callTool(t, cs, name, argsFor(name, nil)))
				if got := f.startsOf(); len(got) != 0 {
					t.Errorf("%s: the searcher was asked %q, want nothing", name, got)
				}
				calls := logs.ToolCalls(t)
				if len(calls) != 1 || calls[0]["outcome"] != "error" {
					t.Errorf("%s: tool call log lines = %v, want one error", name, calls)
				}
			}
		})
	}
}

// TestUnknownPlayerSystemWording checks the text of a player's system the
// source does not know: it names the system, says it is the player's
// current system as read from the game's journal, lists what the source
// offered, and blames no argument.
func TestUnknownPlayerSystemWording(t *testing.T) {
	unknown := func(tool string, candidates ...string) error {
		return &search.UnknownSystemError{Field: startField(tool), Name: playerHome, Candidates: candidates}
	}
	ask := func(t *testing.T, tool string, err error) string {
		t.Helper()
		f := answering(playerHome)
		f.err = err
		cs, logs := connectWithPlayer(t, f, fixedNow, atHome().system)
		text := errorResultText(t, callTool(t, cs, tool, argsFor(tool, nil)))
		if strings.Contains(logs.String(), playerHome) {
			t.Errorf("the log names the player's system: %s", logs.String())
		}
		return text
	}
	t.Run("with_suggestions", func(t *testing.T) {
		for _, name := range allTools {
			text := ask(t, name, unknown(name, "Example Homes", "Example Hold", "A", "B", "C", "D"))
			want := fmt.Sprintf("No %s was named, so the search started from %q, the player's current system as read from the game's journal; "+
				"Spansh knows no system of that name. Spansh offered these names instead: "+
				`"Example Homes", "Example Hold", "A", "B", "C". `+
				"Ask the user which system to start from, and call again with it as %s.", startProp(name), playerHome, startProp(name))
			if text != want {
				t.Errorf("%s:\n got: %s\nwant: %s", name, text, want)
			}
		}
	})
	t.Run("without_suggestions", func(t *testing.T) {
		for _, name := range allTools {
			text := ask(t, name, unknown(name))
			want := fmt.Sprintf("No %s was named, so the search started from %q, the player's current system as read from the game's journal; "+
				"Spansh knows no system of that name. "+
				"Ask the user which system to start from, and call again with it as %s.", startProp(name), playerHome, startProp(name))
			if text != want {
				t.Errorf("%s:\n got: %s\nwant: %s", name, text, want)
			}
		}
	})
	t.Run("names_no_argument", func(t *testing.T) {
		for _, name := range allTools {
			for _, err := range []error{unknown(name), unknown(name, "Example Homes")} {
				text := strings.ToLower(ask(t, name, err))
				for _, unwanted := range []string{"spelling", "misspel", "the argument", "the user meant", "has the value"} {
					if strings.Contains(text, unwanted) {
						t.Errorf("%s: the text says %q, blaming an argument the model did not type: %s", name, unwanted, text)
					}
				}
			}
		}
	})
}

// TestUnknownNamedSystemWordingIsUnchanged checks that a system the model
// named and the source does not know is worded as before, whether or not
// the server can give the player's system; and that on system_distance from
// the player's system, an unknown to_system is worded as the model's.
func TestUnknownNamedSystemWordingIsUnchanged(t *testing.T) {
	const want = `No system is named exactly "Sool". Spansh offered these names instead: "Sol", "Solati". ` +
		`If one of them is the system the user meant, call again with it as %s; otherwise check the spelling with the user.`
	for _, name := range allTools {
		t.Run(name, func(t *testing.T) {
			f := answering("Sool")
			f.err = &search.UnknownSystemError{Field: startField(name), Name: "Sool", Candidates: []string{"Sol", "Solati"}}
			player := atHome()
			cs, _ := connectWithPlayer(t, f, fixedNow, player.system)
			text := errorResultText(t, callTool(t, cs, name, namedArgs(name, "Sool")))
			if w := fmt.Sprintf(want, startProp(name)); text != w {
				t.Errorf("\n got: %s\nwant: %s", text, w)
			}
			if n := player.callCount(); n != 0 {
				t.Errorf("the player's system was asked for %d times, want never", n)
			}
		})
	}
	t.Run("to_system_from_the_players_system", func(t *testing.T) {
		f := answering(playerHome)
		f.err = &search.UnknownSystemError{Field: "To", Name: "Colonnia", Candidates: []string{"Colonia"}}
		cs, _ := connectWithPlayer(t, f, fixedNow, atHome().system)
		text := errorResultText(t, callTool(t, cs, systemDistance, map[string]any{"to_system": "Colonnia"}))
		want := `No system is named exactly "Colonnia". Spansh offered these names instead: "Colonia". ` +
			`If one of them is the system the user meant, call again with it as to_system; otherwise check the spelling with the user.`
		if text != want {
			t.Errorf("\n got: %s\nwant: %s", text, want)
		}
	})
}

// TestPlayerSystemNeverReachesTheLog checks that the log line of a search
// from the player's system holds no part of the text of an error that can
// carry the system's name: a contract breach, whose detail quotes the
// system and a row near it, and an error the tools would pass on unchanged,
// such as a request address that does not parse. The line still says the
// call failed, and how. A named search logs what it always did.
func TestPlayerSystemNeverReachesTheLog(t *testing.T) {
	const row = "Example Row Station"
	breach := &search.SourceContractError{
		Source: "spansh",
		Detail: fmt.Sprintf("row %q is 9 ly from %q, beyond the limit", row, playerHome),
		Err:    errors.New("the cause " + playerHome),
	}
	parseErr := &url.Error{Op: "parse", URL: "http://example.invalid/api?q=" + url.QueryEscape(playerHome) + "&near=" + playerHome, Err: errors.New("invalid character")}
	for _, c := range []struct {
		name      string
		err       error
		wantLevel string
		wantError string // a part of the log line's error, for the kind
	}{
		{"source_contract_breach", breach, "WARN", "broke its contract"},
		{"unexpected_error", parseErr, "ERROR", "unexpected error"},
	} {
		t.Run(c.name, func(t *testing.T) {
			for _, name := range allTools {
				f := answering(playerHome)
				f.err = c.err
				cs, logs := connectWithPlayer(t, f, fixedNow, atHome().system)
				errorResultText(t, callTool(t, cs, name, argsFor(name, nil)))
				calls := logs.ToolCalls(t)
				if len(calls) != 1 {
					t.Fatalf("%s: %d tool call log lines, want 1", name, len(calls))
				}
				detail, _ := calls[0]["error"].(string)
				if calls[0]["level"] != c.wantLevel || !strings.Contains(detail, c.wantError) {
					t.Errorf("%s: the log line does not say the call failed, and how: %v", name, calls[0])
				}
				for _, part := range []string{playerHome, row, c.err.Error()} {
					if strings.Contains(logs.String(), part) {
						t.Errorf("%s: the log holds %q: %s", name, part, logs.String())
					}
				}
			}
		})
	}
	t.Run("named_search_logs_as_before", func(t *testing.T) {
		f := answering("Sol")
		f.err = breach
		cs, logs := connectWithPlayer(t, f, fixedNow, atHome().system)
		errorResultText(t, callTool(t, cs, findStations, namedArgs(findStations, "Sol")))
		if !strings.Contains(logs.String(), row) {
			t.Errorf("a named search no longer logs the breach's detail: %s", logs.String())
		}
	})
	t.Run("a_row_without_its_offer", func(t *testing.T) {
		// The mapping of an answer can fail too, quoting a row's name.
		f := answering(playerHome)
		f.page.Stations = []search.Station{{Name: row, SystemName: playerHome}}
		cs, logs := connectWithPlayer(t, f, fixedNow, atHome().system)
		errorResultText(t, callTool(t, cs, findCommodityMarkets, argsFor(findCommodityMarkets, nil)))
		if strings.Contains(logs.String(), row) || strings.Contains(logs.String(), playerHome) {
			t.Errorf("the log holds the row or the system: %s", logs.String())
		}
	})
}

// TestRegisterWithNoPlayerSystem checks that Register accepts a nil
// function: a named search works, and a search with no system named gets
// the text that asks for one.
func TestRegisterWithNoPlayerSystem(t *testing.T) {
	s := mcp.NewServer(&mcp.Implementation{Name: "searchtools-test", Version: "v0.0.0"}, nil)
	if err := searchtools.Register(s, answering("Sol"), nil, searchtools.Journal{DirFlag: journalDirFlag}, nil); err != nil {
		t.Fatalf("Register with no player's system: %v", err)
	}
	cs := mcptest.Connect(t, s, mcptest.Newest)
	_, got := mcptest.Answer(t, callTool(t, cs, findStations, namedArgs(findStations, "Sol")))
	if got["reference_system"] != "Sol" {
		t.Errorf("a named search does not answer: %v", got)
	}
	text := errorResultText(t, callTool(t, cs, findStations, argsFor(findStations, nil)))
	if !strings.Contains(text, "this server was started with no way to read the player's position") {
		t.Errorf("a search with no system named does not ask for one: %s", text)
	}
}

// errorResultText returns the text of an error result, failing the test
// when the result is not an error.
func errorResultText(t *testing.T, res *mcp.CallToolResult) string {
	t.Helper()
	text := mcptest.OnlyText(t, res)
	if !res.IsError {
		t.Fatalf("the result is not an error: %s", text)
	}
	return text
}
