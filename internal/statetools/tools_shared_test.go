package statetools_test

import (
	"context"
	"fmt"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
	"github.com/Nick-Anderssohn/elite-mcp/internal/toolkit"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The subtests of the tests every state tool shares, for ship_loadout and
// plotted_route: the schema, the fields that reach the model, and the
// largest answer. Those of materials and ship_cargo are in their own files.

// TestSchemaComesFromDomain checks that each limit and default of a state
// tool's schema is commander's, and that the schema refuses what it limits.
func TestSchemaComesFromDomain(t *testing.T) {
	t.Run("ship_loadout", func(t *testing.T) {
		fake := &fakeTracker{loadout: loadoutView()}
		cs, _ := connect(t, fake)
		props := viewOf(t, listedTool(t, cs, shipLoadout).InputSchema).Properties

		modules := props["modules"]
		if modules.MaxItems == nil || *modules.MaxItems != commander.MaxDetailedModules {
			t.Errorf("modules maxItems = %v, want %d", modules.MaxItems, commander.MaxDetailedModules)
		}
		if modules.Items == nil || modules.Items.Type != "string" {
			t.Errorf("modules items = %+v, want strings", modules.Items)
		}
		engineering := props["engineering"]
		if !reflect.DeepEqual(engineering.Enum, []any{"any", "engineered", "not_engineered"}) || engineering.Default != "any" {
			t.Errorf("engineering enum, default = %v, %v; want any, engineered, not_engineered with any", engineering.Enum, engineering.Default)
		}
		if len(props) != 3 {
			t.Errorf("the schema has %d properties, want modules, engineering and ship_id", len(props))
		}
		checkShipIDSchema(t, cs, fake, shipLoadout, map[string]any{}, props)

		// More names than the limit, and a filter not in the list, are
		// refused before the tracker is asked.
		var names []string
		for i := range commander.MaxDetailedModules + 1 {
			names = append(names, fmt.Sprintf("Slot%02d_Size1", i+1))
		}
		for _, args := range []map[string]any{{"modules": names}, {"engineering": "some"}} {
			res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: shipLoadout, Arguments: args})
			if err == nil && !res.IsError {
				t.Errorf("the call %v was accepted", args)
			}
		}
		if fake.calls != 0 {
			t.Errorf("the tracker was asked %d times, want none", fake.calls)
		}
	})

	t.Run("plotted_route", func(t *testing.T) {
		fake := &fakeTracker{route: routeView()}
		cs, _ := connect(t, fake)
		props := viewOf(t, listedTool(t, cs, plottedRoute).InputSchema).Properties

		limit := props["limit"]
		if limit.Minimum == nil || *limit.Minimum != 1 || limit.Maximum == nil || *limit.Maximum != commander.MaxRouteStops {
			t.Errorf("limit minimum, maximum = %v, %v; want 1, %d", limit.Minimum, limit.Maximum, commander.MaxRouteStops)
		}
		if limit.Default != float64(commander.DefaultRouteStops) {
			t.Errorf("limit default = %v, want %d", limit.Default, commander.DefaultRouteStops)
		}
		page := props["page"]
		if page.Minimum == nil || *page.Minimum != 0 || page.Default != 0.0 {
			t.Errorf("page minimum, default = %v, %v; want 0, 0", page.Minimum, page.Default)
		}
		if len(props) != 2 {
			t.Errorf("the schema has %d properties, want limit and page", len(props))
		}
		for _, args := range []map[string]any{{"limit": commander.MaxRouteStops + 1}, {"limit": 0}, {"page": -1}} {
			res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: plottedRoute, Arguments: args})
			if err == nil && !res.IsError {
				t.Errorf("the call %v was accepted", args)
			}
		}
		if fake.calls != 0 {
			t.Errorf("the tracker was asked %d times, want none", fake.calls)
		}

		// The default limit is commander's.
		v := routeView()
		var ahead []commander.PlottedStop
		for range commander.DefaultRouteStops + 1 {
			ahead = append(ahead, v.Route.Ahead[0])
		}
		v.Route.Ahead = ahead
		_, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{})
		if n := len(rowsOf(t, got, "stops")); n != commander.DefaultRouteStops || got["next_page"] != 1.0 {
			t.Errorf("a call with no limit gives %d stops and next_page %v, want %d and 1", n, got["next_page"], commander.DefaultRouteStops)
		}
	})
	t.Run("materials", schemaOfMaterials)
	t.Run("ship_cargo", schemaOfShipCargo)
	t.Run("engineers", schemaOfEngineers)
	t.Run("engineering_plan", schemaOfEngineeringPlan)
	t.Run("material_trade", schemaOfMaterialTrade)
	t.Run("synthesis", schemaOfSynthesis)
	t.Run("stored_ships", schemaOfStoredShips)
	t.Run("stored_modules", schemaOfStoredModules)
	t.Run("current_system_signals", schemaOfCurrentSystemSignals)
	t.Run("trade_log", schemaOfTradeLog)
	t.Run("current_market", schemaOfCurrentMarket)
	t.Run("exobiology_log", schemaOfExobiologyLog)
	t.Run("career_statistics", schemaOfCareerStatistics)
	t.Run("faction_reputation", schemaOfFactionReputation)
}

// longText is a text of n characters, longer than any name in the game.
func longText(n int) string { return strings.Repeat("W", n) }

// storedAnswerKinds are the warning kinds only the answers about stored
// ships and modules give, for the rows they show: commander never puts them
// in a Meta, so no other answer can carry them.
var storedAnswerKinds = []commander.WarningKind{commander.WarnStationNotNamed, commander.WarnStoredEngineeringNotKnown}

// largestWarnings is every warning kind an answer that shows no stored ship
// or module can carry, with the largest count, and a material's symbol and
// reason longer than any in the table, each marked.
func largestWarnings() []commander.Warning {
	var out []commander.Warning
	for _, w := range largestWarningsOfEveryKind() {
		if !slices.Contains(storedAnswerKinds, w.Kind) {
			out = append(out, w)
		}
	}
	return out
}

// sideFileKinds are the warning kinds that come of a side file or of the
// loadout's own figures. commander's EngineeringInputs reads no side file and
// adds no warning of the loadout, which its test
// TestEngineeringInputsCarryNoSideFileWarning holds, so no engineering_plan
// answer can carry them.
var sideFileKinds = []commander.WarningKind{
	commander.WarnSideFileNotReady, commander.WarnSideFileOfAnotherCommander, commander.WarnFiguresOlderThanModules,
	commander.WarnPowerDrawStale, commander.WarnRoutePlottedElsewhere, commander.WarnCargoFileOfTheSRV,
	commander.WarnLegalStateNotListed, commander.WarnSideFileUnusable,
}

// largestPlanWarnings is every warning kind an engineering_plan answer can
// carry: largestWarnings without sideFileKinds.
func largestPlanWarnings() []commander.Warning {
	var out []commander.Warning
	for _, w := range largestWarnings() {
		if !slices.Contains(sideFileKinds, w.Kind) {
			out = append(out, w)
		}
	}
	return out
}

// largestWarningsOfEveryKind is every warning kind, with the largest count,
// and a material's symbol and reason longer than any in the table, each
// marked: the warnings of the largest answer about stored ships or modules.
func largestWarningsOfEveryKind() []commander.Warning {
	var out []commander.Warning
	for _, k := range warningKinds {
		out = append(out, markedWarning(commander.Warning{
			Kind: k.kind, Count: 999999999, File: commander.ModulePowerSideFile,
			Symbol: "M-" + longText(58), Reason: "M-" + longText(198),
		}))
	}
	return out
}

// markedWarning returns w with a marker in each text it can hold that it
// does not fill.
func markedWarning(w commander.Warning) commander.Warning {
	if w.Symbol == "" {
		w.Symbol = "M-warningsymbol"
	}
	if w.Reason == "" {
		w.Reason = "M-warningreason"
	}
	if w.Group == "" {
		w.Group = "M-warninggroup"
	}
	return w
}

// largestModule is a module with every field filled, each text long and
// each ammunition figure the largest an int holds.
func largestModule(slot string, values int) commander.Fitted {
	long := longText(60)
	e := engineered(long, 5, 0.123456789)
	e.Engineer, e.Effect, e.EffectName = commander.Some(long), commander.Some(long), commander.Some(long)
	for range values {
		e.Values = append(e.Values, commander.Modifier{
			Label: long, Value: commander.Some(-123456.789012), OriginalValue: commander.Some(-123456.789012),
			LessIsGood: commander.Some(true), ValueStr: commander.Some(long),
		})
	}
	return commander.Fitted{
		Slot: slot, SlotKind: gamedata.SlotOptional, Code: long,
		InTable: true,
		OnKnown: commander.KnownYes, On: commander.Some(true), Priority: commander.Some(4),
		AmmoInClip: commander.Some(math.MaxInt), AmmoInHopper: commander.Some(math.MaxInt),
		PowerMW: commander.Some(12.345678), Engineering: e,
	}
}

// longestBlueprint is the blueprint whose English name on a module group it
// fits is the longest in the table, named for that group, and the group.
func longestBlueprint() (gamedata.ModuleGroup, gamedata.Blueprint) {
	var group gamedata.ModuleGroup
	var longest gamedata.Blueprint
	for _, g := range gamedata.ModuleGroups() {
		for _, b := range gamedata.BlueprintsFor(g) {
			if len(b.Name) > len(longest.Name) {
				group, longest = g, b
			}
		}
	}
	return group, longest
}

// largestLoadoutView is a view of slots modules, each as largestModule
// makes it but with the blueprint whose English name is the longest, every
// part known and every warning given. Its rebuy cost is the largest an int64
// holds; largestShipLoadout also asks it with a rebuy cost of 0, whose note
// is longer than any figure.
func largestLoadoutView(slots, values int) commander.LoadoutView {
	v := loadoutView()
	long := longText(60)
	v.Ship = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: long, TypeName: long,
		ID: commander.Some(commander.ShipID(1<<63 + 12345)), Name: commander.Some(long), Ident: commander.Some(long),
	}
	v.Loadout.ModulesChangedAt = changedAt
	v.Loadout.Figures.Rebuy = commander.Some(int64(math.MaxInt64))
	v.Loadout.Modules = nil
	group, blueprint := longestBlueprint()
	for i := range slots {
		m := largestModule(fmt.Sprintf("%s%03d", longText(57), i), values)
		m.Module.Name, m.Module.Rating, m.Module.Mount = long, "A", gamedata.MountGimballed
		m.Module.Class, m.Module.HasClass, m.Module.Group = 8, true, group
		m.Engineering.Blueprint = commander.Some(blueprint.Key)
		v.Loadout.Modules = append(v.Loadout.Modules, m)
	}
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	return v
}

// fitsBudget fails the test when text is over the result budget, and logs
// how much of it the answer takes.
func fitsBudget(t *testing.T, text string) {
	t.Helper()
	t.Logf("largest answer: %d characters of a budget of %d", len(text), toolkit.ResultBudgetChars)
	if len(text) > toolkit.ResultBudgetChars {
		t.Errorf("largest answer is %d characters, over the budget of %d", len(text), toolkit.ResultBudgetChars)
	}
}

// largestShipSlots is more slots than any ship has that are not cosmetic:
// the largest ships have about 35.
const largestShipSlots = 45

// largestShipLoadout is every slot of a ship larger than the largest,
// without modified values.
func largestShipLoadout(t *testing.T) {
	v := largestLoadoutView(largestShipSlots, 12)
	text, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
	rows := rowsOf(t, got, "modules")
	if n := len(rows); n != largestShipSlots {
		t.Fatalf("the answer lists %d modules, want %d", n, largestShipSlots)
	}
	if _, longest := longestBlueprint(); rows[0]["blueprint_name"] != longest.Name {
		t.Fatalf("a module's blueprint_name = %v, want the longest in the table, %q", rows[0]["blueprint_name"], longest.Name)
	}
	requireLargestAmmunition(t, got, rows)
	fitsBudget(t, text)

	// A rebuy cost of 0 brings its note, longer than any figure.
	v.Loadout.Figures.Rebuy = commander.Some(int64(0))
	text, got = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
	if got["rebuy_cost_note"] == nil {
		t.Fatalf("the answer has no rebuy_cost_note with a rebuy cost of 0")
	}
	fitsBudget(t, text)

	// The same ship in storage, asked by its id: ship_in_storage and the
	// draw's entry of not_known in place of the draw and the modules'
	// figures.
	text, got = answerTo(t, &fakeTracker{shipLoadout: asStored(v)}, shipLoadout, map[string]any{"ship_id": 1})
	if got["ship_in_storage"] != true {
		t.Fatalf("the answer of a ship in storage has no ship_in_storage")
	}
	fitsBudget(t, text)
}

// requireLargestAmmunition fails the test unless every row of a largest
// answer has both ammunition figures and the answer has its note, so that
// the budget is checked with them.
func requireLargestAmmunition(t *testing.T, got map[string]any, rows []map[string]any) {
	t.Helper()
	for _, r := range rows {
		if r["ammo_in_clip"] == nil || r["ammo_in_hopper"] == nil {
			t.Fatalf("the row of %v lacks an ammunition figure: %v", r["slot"], r)
		}
	}
	if got["ammunition_note"] == nil || got["rebuy_cost_cr"] == nil {
		t.Fatalf("the answer lacks its ammunition_note or rebuy_cost_cr")
	}
}

// largestShipLoadoutDetailed is the most modules one call may ask for in
// full, each with twelve modified values.
func largestShipLoadoutDetailed(t *testing.T) {
	v := largestLoadoutView(largestShipSlots, 12)
	var names []string
	for _, m := range v.Loadout.Modules[:commander.MaxDetailedModules] {
		names = append(names, m.Slot)
	}
	text, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": names})
	rows := rowsOf(t, got, "modules")
	if len(rows) != commander.MaxDetailedModules {
		t.Fatalf("the answer lists %d modules, want %d", len(rows), commander.MaxDetailedModules)
	}
	if values, _ := rows[0]["modified_values"].([]any); len(values) != 12 {
		t.Fatalf("a module has %d modified values, want 12", len(values))
	}
	requireLargestAmmunition(t, got, rows)
	fitsBudget(t, text)

	v.Loadout.Figures.Rebuy = commander.Some(int64(0))
	text, _ = answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": names})
	fitsBudget(t, text)

	text, got = answerTo(t, &fakeTracker{shipLoadout: asStored(v)}, shipLoadout, map[string]any{"ship_id": 1, "modules": names})
	if got["ship_in_storage"] != true || len(rowsOf(t, got, "modules")) != commander.MaxDetailedModules {
		t.Fatalf("the answer of a ship in storage is not the largest")
	}
	fitsBudget(t, text)
}

// largestPlottedRoute is a full page of the longest route, every name long.
func largestPlottedRoute(t *testing.T) {
	v := routeView()
	long := longText(60)
	star, _ := gamedata.StarClassOf("N")
	var ahead []commander.PlottedStop
	for range commander.MaxRouteStops + 1 {
		ahead = append(ahead, commander.PlottedStop{
			System: long, StarClass: long, Star: star, InTable: true, JumpLY: commander.Some(123.456789),
		})
	}
	v.Route.Ahead, v.Route.Destination = ahead, ahead[0]
	v.Route.DistanceLeftLY = 123456.789
	v.Route.PlayerSystem.System = long
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	text, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{"limit": commander.MaxRouteStops})
	if n := len(rowsOf(t, got, "stops")); n != commander.MaxRouteStops {
		t.Fatalf("the answer lists %d stops, want %d", n, commander.MaxRouteStops)
	}
	if got["player_system"] != long || got["on_route"] != true {
		t.Fatalf("player_system, on_route = %v, %v; want both, as in the largest answer", got["player_system"], got["on_route"])
	}
	fitsBudget(t, text)
}

// The fields of the envelope, which every state answer may hold.
var envelopeFields = []string{
	"as_of", "age_seconds", "game_state", "login_in_progress",
	"not_known", "not_known[]", "not_known[].part", "not_known[].why", "not_known[].how_to_get_it",
	"warnings", "warnings[]", "data_source",
}

// shipLoadoutFields are the property paths ship_loadout may answer with.
var shipLoadoutFields = append([]string{
	"ship", "ship.type", "ship.type_code", "ship.name", "ship.ident", "ship.id", "ship_in_storage",
	"loadout_as_of", "modules_changed_at", "max_jump_range_ly", "unladen_mass_t", "cargo_capacity_t", "fuel_capacity_t", "fuel_reserve_t",
	"rebuy_cost_cr", "rebuy_cost_note", "ammunition_note",
	"power", "power.capacity_mw", "power.capacity_source", "power.draw_mw", "power.draw_retracted_mw", "power.draw_as_of", "power.draw_is_stale",
	"modules", "modules[]", "modules[].slot", "modules[].slot_kind", "modules[].name", "modules[].class", "modules[].rating", "modules[].mount",
	"modules[].code", "modules[].on", "modules[].priority", "modules[].ammo_in_clip", "modules[].ammo_in_hopper", "modules[].power_mw", "modules[].engineer", "modules[].blueprint", "modules[].blueprint_name", "modules[].grade",
	"modules[].grade_progress_percent", "modules[].experimental_effect", "modules[].experimental_effect_code",
	"modules[].modified_values", "modules[].modified_values[]", "modules[].modified_values[].label", "modules[].modified_values[].value",
	"modules[].modified_values[].original_value", "modules[].modified_values[].less_is_good", "modules[].modified_values[].value_text",
	"cosmetic_slots_left_out",
}, envelopeFields...)

// onlyListedShipLoadout fills a loadout view with a marker in every text it
// can hold, asks for its one module in full, and checks that the answer
// holds only ship_loadout's fields, each marker only where its field goes,
// and no marker of what the tables say that the answer does not show.
func onlyListedShipLoadout(t *testing.T) {
	e := engineered("M-blueprint", 5, 0.5)
	e.Engineer, e.Effect, e.EffectName = commander.Some("M-engineer"), commander.Some("M-effectcode"), commander.Some("M-effectname")
	e.Values = []commander.Modifier{{
		Label: "M-label", Value: commander.Some(9501.0), OriginalValue: commander.Some(9502.0),
		LessIsGood: commander.Some(true), ValueStr: commander.Some("M-valuetext"), ValueStrText: commander.Some("M-valuedisplay"),
	}, {
		Label: "M-secondlabel", Value: commander.Some(9503.0), OriginalValue: commander.Some(9504.0),
		LessIsGood: commander.Some(false), ValueStr: commander.Some("M-plaintext"), ValueStrText: commander.Some("M-seconddisplay"),
	}}
	m := commander.Fitted{
		Slot: "M-slotname", SlotKind: "M-kindofslot", Code: "M-fittedcode",
		Module: gamedataModule("M-modulecode", "M-stem", "M-modname", "M-group", "M-rating", "M-mount", "M-size"), InTable: true,
		OnKnown: commander.KnownYes, On: commander.Some(true), Priority: commander.Some(9601), PowerMW: commander.Some(9602.0),
		AmmoInClip: commander.Some(9603), AmmoInHopper: commander.Some(9604),
		Engineering: e,
	}
	v := loadoutView()
	v.Ship = commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "M-shiptypecode", TypeName: "M-shiptypename",
		ID: commander.Some(commander.ShipID(9301)), Name: commander.Some("M-shipname"), Ident: commander.Some("M-shipident"),
	}
	v.Loadout.ModulesChangedAt = changedAt
	v.Loadout.Figures.Rebuy = commander.Some(int64(0))
	v.Loadout.Modules = []commander.Fitted{m}
	v.Power.CapacitySource = commander.CapacityFromEngineering
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "LoadoutView")
	// The second value has no display text, so its plain text is shown; the
	// first is shown by its display text alone.
	v.Loadout.Modules[0].Engineering.Values[1].ValueStrText = commander.Opt[string]{}

	text, got := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{"modules": []string{"M-slotname"}})
	onlyListed(t, text, got, shipLoadoutFields, map[string]string{
		"M-shiptypecode": "ship.type_code", "M-shiptypename": "ship.type", "M-shipname": "ship.name", "M-shipident": "ship.ident",
		"M-slotname": "modules[].slot", "M-kindofslot": "modules[].slot_kind", "M-fittedcode": "modules[].code",
		"M-modname": "modules[].name", "M-rating": "modules[].rating", "M-mount": "modules[].mount",
		"M-engineer": "modules[].engineer", "M-blueprint": "modules[].blueprint",
		"M-effectcode": "modules[].experimental_effect_code", "M-effectname": "modules[].experimental_effect",
		"M-label": "modules[].modified_values[].label", "M-valuedisplay": "modules[].modified_values[].value_text",
		"M-secondlabel": "modules[].modified_values[].label", "M-plaintext": "modules[].modified_values[].value_text",
	})
	for _, hidden := range []string{"M-modulecode", "M-stem", "M-group", "M-size", "M-valuetext", "M-seconddisplay"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}

	// The same view of a ship in storage, asked by its id: the same fields,
	// and ship_in_storage.
	stored := v
	stored.Whose = commander.ShipInStorage
	text, got = answerTo(t, &fakeTracker{shipLoadout: stored}, shipLoadout, map[string]any{"ship_id": 9301, "modules": []string{"M-slotname"}})
	onlyListed(t, text, got, shipLoadoutFields, map[string]string{
		"M-shiptypecode": "ship.type_code", "M-shiptypename": "ship.type", "M-shipname": "ship.name", "M-shipident": "ship.ident",
	})
	if got["ship_in_storage"] != true {
		t.Errorf("ship_in_storage = %v; the test no longer reaches it", got["ship_in_storage"])
	}
}

// gamedataModule is what the tables say about a module, every text given.
func gamedataModule(code, stem, name, group, rating, mount, size string) gamedata.Module {
	return gamedata.Module{
		Code: code, Stem: stem, Name: name, Group: gamedata.ModuleGroup(group), Class: 9701, HasClass: true,
		Rating: rating, Mount: gamedata.Mount(mount), Size: gamedata.HardpointSize(size),
	}
}

// plottedRouteFields are the property paths plotted_route may answer with.
var plottedRouteFields = append([]string{
	"has_route", "plotted_at", "player_system", "on_route", "jumps_left", "distance_left_ly", "scoopable_stops_left",
	"destination", "destination.system", "destination.star_class", "destination.star_kind", "destination.scoopable", "destination.jump_ly",
	"stops", "stops[]", "stops[].system", "stops[].star_class", "stops[].star_kind", "stops[].scoopable", "stops[].jump_ly",
	"stops_total", "page", "next_page",
}, envelopeFields...)

// onlyListedPlottedRoute is onlyListedShipLoadout for plotted_route.
func onlyListedPlottedRoute(t *testing.T) {
	marked := func(system, class, code, kind string) commander.PlottedStop {
		return commander.PlottedStop{
			System: system, StarClass: class, InTable: true,
			Star:   gamedata.StarClass{Code: code, IsStar: true, Kind: kind, Scoopable: true},
			JumpLY: commander.Some(9801.0),
		}
	}
	v := routeView()
	v.Route.Ahead = []commander.PlottedStop{
		marked("M-system", "M-starclass", "M-starcode", "M-starkind"),
		marked("M-system", "M-starclass", "M-starcode", "M-starkind"),
	}
	v.Route.Destination = marked("M-destsystem", "M-destclass", "M-destcode", "M-destkind")
	v.Route.PlayerSystem.System = "M-playersystem"
	v.LoginArriving = true
	v.Warnings = largestWarnings()
	requireEveryStringMarked(t, reflect.ValueOf(v), "RouteView")

	text, got := answerTo(t, &fakeTracker{route: v}, plottedRoute, map[string]any{"limit": 1})
	onlyListed(t, text, got, plottedRouteFields, map[string]string{
		"M-system": "stops[].system", "M-starclass": "stops[].star_class", "M-starkind": "stops[].star_kind",
		"M-destsystem": "destination.system", "M-destclass": "destination.star_class", "M-destkind": "destination.star_kind",
		"M-playersystem": "player_system",
	})
	for _, hidden := range []string{"M-starcode", "M-destcode"} {
		if strings.Contains(text, hidden) {
			t.Errorf("the answer holds %s, which no field shows", hidden)
		}
	}
	if got["next_page"] != 1.0 {
		t.Errorf("next_page = %v; the test no longer reaches it", got["next_page"])
	}
}
