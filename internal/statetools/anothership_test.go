package statetools_test

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/mcptest"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The tests of ship_loadout and engineering_plan asked for a ship by its id,
// ship_id.

// storedShipID is the made-up id of the views' ship in storage.
const storedShipID = 11

// storedLoadoutAt is when the game wrote the stored ship's loadout, made up.
var storedLoadoutAt = fixedNow.Add(-50 * time.Hour)

// storedShip is the views' ship in storage, with made-up values.
func storedShip() commander.ShipIdentity {
	return commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "type6", TypeName: "Type-6 Transporter",
		ID: commander.Some(commander.ShipID(storedShipID)), Name: commander.Some("Made Up Hauler"), Ident: commander.Some("EX-11"),
	}
}

// asStored turns a view of loadoutView's loadout into one of a ship in
// storage, as commander gives it: the case, a draw of NotTheShipFlown with no
// figure, and no module's figure. The ship is left as it is.
func asStored(v commander.LoadoutView) commander.LoadoutView {
	v.Whose = commander.ShipInStorage
	v.Power.Draw, v.Power.DrawMW, v.Power.DrawRetractedMW, v.Power.DrawAsOf, v.Power.DrawIsStale = commander.NotTheShipFlown, 0, 0, time.Time{}, false
	v.Loadout.Modules = slices.Clone(v.Loadout.Modules)
	for i := range v.Loadout.Modules {
		v.Loadout.Modules[i].PowerMW = commander.Opt[float64]{}
	}
	return v
}

// storedLoadoutView is loadoutView's loadout on the ship in storage.
func storedLoadoutView() commander.LoadoutView {
	v := asStored(loadoutView())
	v.Ship = storedShip()
	v.Loadout.ShipID, v.Loadout.AsOf = storedShipID, storedLoadoutAt
	return v
}

// flownByID is loadoutView as LoadoutOfShip gives it for the ship flown's id.
func flownByID() commander.LoadoutView {
	v := loadoutView()
	v.Whose = commander.TheShipFlown
	return v
}

// refusedView is a view of a case commander refuses: no ship, no loadout and
// no power, with its Meta.
func refusedView(whose commander.WhoseShip) commander.LoadoutView {
	return commander.LoadoutView{Meta: loadoutView().Meta, Whose: whose}
}

// notThePlayersText and cannotBeToldText are the two refusals, word for
// word, for the id id.
func notThePlayersText(id uint64) string {
	return fmt.Sprintf("No ship of the player has the id %d: it is not the ship the player flies, "+
		"and none of the stored ships the server holds has that id. "+
		"A ship that was sold is no longer the player's, and is not reported even where the journals still hold its loadout. "+
		"Call stored_ships for the ids: flying.id is the ship flown's, and each row of ships has its own. "+
		"Then call again with one of them in ship_id, or without ship_id for the ship the player flies.", id)
}

func cannotBeToldText(id uint64) string {
	return fmt.Sprintf("The server cannot tell whether a ship of the id %d is the player's: "+
		"the journal files it reads, those of the last %d days, do not hold both the ship the player flies and the game's list of stored ships. "+
		"The game writes that list when the player opens the shipyard at any station, and the ship flown at each login aboard a ship. "+
		"Call again without ship_id for the ship the player flies.", id, lookBackDaysOf)
}

// storedDrawWhy is why a ship in storage has no draw, word for word.
const storedDrawWhy = "This ship is in storage, and the game keeps one power file, ModulesInfo.json, which it writes for the ship the player is aboard, " +
	"so the server gives no draw for a ship in storage."

// storedNameWhy is why a ship in storage's name or ident is not known.
const storedNameWhy = "No journal file the server read gives it for this ship, which is in storage."

// checkShipIDSchema checks ship_id of a tool's input schema: a whole number
// or null, of 0 or more, and that a negative or a fraction is refused before
// the tracker is asked. args is a call the tool accepts otherwise.
func checkShipIDSchema(t *testing.T, cs *mcp.ClientSession, fake *fakeTracker, tool string, args map[string]any, props map[string]schemaView) {
	t.Helper()
	id, ok := props["ship_id"]
	if !ok {
		t.Fatalf("%s has no ship_id", tool)
	}
	if !reflect.DeepEqual(id.Type, []any{"null", "integer"}) || id.Minimum == nil || *id.Minimum != 0 || id.Default != nil {
		t.Errorf("ship_id type, minimum, default = %v, %v, %v; want null or integer, 0, none", id.Type, id.Minimum, id.Default)
	}
	before := fake.calls
	for _, bad := range []any{-1, 1.5, "11"} {
		call := maps.Clone(args)
		call["ship_id"] = bad
		res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: tool, Arguments: call})
		if err == nil && !res.IsError {
			t.Errorf("ship_id %v was accepted", bad)
		}
	}
	if fake.calls != before {
		t.Errorf("the tracker was asked %d times for a ship_id refused, want none", fake.calls-before)
	}
}

// askedOf calls tool with args and returns the questions the fake was asked
// and the ids it was asked by.
func askedOf(t *testing.T, fake *fakeTracker, tool string, args map[string]any) ([]string, []commander.ShipID) {
	t.Helper()
	cs, _ := connect(t, fake)
	mcptest.Answer(t, callTool(t, cs, tool, args))
	return fake.asked, fake.ids
}

func TestShipLoadoutOfAShip(t *testing.T) {
	fake := func() *fakeTracker { return &fakeTracker{loadout: loadoutView(), shipLoadout: storedLoadoutView()} }

	t.Run("asks_by_id", func(t *testing.T) {
		asked, ids := askedOf(t, fake(), shipLoadout, map[string]any{"ship_id": storedShipID})
		if !slices.Equal(asked, []string{"loadout_of_ship"}) || !slices.Equal(ids, []commander.ShipID{storedShipID}) {
			t.Errorf("asked %v by %v, want loadout_of_ship once by %d", asked, ids, storedShipID)
		}
	})
	t.Run("zero_is_an_id", func(t *testing.T) {
		asked, ids := askedOf(t, fake(), shipLoadout, map[string]any{"ship_id": 0})
		if !slices.Equal(asked, []string{"loadout_of_ship"}) || !slices.Equal(ids, []commander.ShipID{0}) {
			t.Errorf("asked %v by %v, want loadout_of_ship once by 0", asked, ids)
		}
	})
	t.Run("left_out_asks_as_before", func(t *testing.T) {
		f := fake()
		asked, ids := askedOf(t, f, shipLoadout, map[string]any{})
		if !slices.Equal(asked, []string{"loadout"}) || len(ids) != 0 {
			t.Errorf("asked %v by %v, want loadout once by no id", asked, ids)
		}
		_, got := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{})
		if _, ok := got["ship_in_storage"]; ok {
			t.Errorf("the answer without ship_id has ship_in_storage")
		}
	})
	t.Run("null_is_left_out", func(t *testing.T) {
		asked, ids := askedOf(t, fake(), shipLoadout, map[string]any{"ship_id": nil})
		if !slices.Equal(asked, []string{"loadout"}) || len(ids) != 0 {
			t.Errorf("asked %v by %v, want loadout once by no id", asked, ids)
		}
	})
	t.Run("a_stored_ship", func(t *testing.T) {
		_, got := answerTo(t, fake(), shipLoadout, map[string]any{"ship_id": storedShipID})
		if got["ship_in_storage"] != true {
			t.Errorf("ship_in_storage = %v, want true", got["ship_in_storage"])
		}
		want := map[string]any{"type": "Type-6 Transporter", "type_code": "type6", "name": "Made Up Hauler", "ident": "EX-11", "id": float64(storedShipID)}
		if !reflect.DeepEqual(got["ship"], want) {
			t.Errorf("ship = %v, want %v", got["ship"], want)
		}
		if got["loadout_as_of"] != timestamp(storedLoadoutAt) || got["rebuy_cost_cr"] != 2345678.0 {
			t.Errorf("loadout_as_of %v, rebuy_cost_cr %v; want the stored loadout's", got["loadout_as_of"], got["rebuy_cost_cr"])
		}
		power, _ := got["power"].(map[string]any)
		if !reflect.DeepEqual(power, map[string]any{"capacity_mw": 15.3, "capacity_source": "table"}) {
			t.Errorf("power = %v, want the capacity and no draw", power)
		}
		for _, row := range rowsOf(t, got, "modules") {
			if _, ok := row["power_mw"]; ok {
				t.Errorf("the row of %v has a power_mw", row["slot"])
			}
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"power.draw_mw"}) {
			t.Errorf("not_known = %v, want the draw alone", parts)
		}
		if e := notKnownEntry(t, got, "power.draw_mw"); e["why"] != storedDrawWhy {
			t.Errorf("why = %q, want %q", e["why"], storedDrawWhy)
		}
	})
	t.Run("the_ship_flown_by_its_id", func(t *testing.T) {
		_, byID := answerTo(t, &fakeTracker{shipLoadout: flownByID()}, shipLoadout, map[string]any{"ship_id": 3})
		_, plain := answerTo(t, &fakeTracker{loadout: loadoutView()}, shipLoadout, map[string]any{})
		if !reflect.DeepEqual(byID, plain) {
			t.Errorf("the answer by the ship flown's id is\n%v\nwant the answer without ship_id\n%v", byID, plain)
		}
	})
	t.Run("loadout_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.BeyondLookBack} {
			v := storedLoadoutView()
			v.Loadout = commander.Loadout{Known: k}
			v.Power = commander.Power{Capacity: k, Draw: commander.NotTheShipFlown}
			_, got := answerTo(t, &fakeTracker{shipLoadout: v}, shipLoadout, map[string]any{"ship_id": storedShipID})
			if got["ship_in_storage"] != true || got["ship"] == nil {
				t.Errorf("%v: ship %v, ship_in_storage %v; want both", k, got["ship"], got["ship_in_storage"])
			}
			for _, absent := range []string{"modules", "loadout_as_of", "power"} {
				if _, ok := got[absent]; ok {
					t.Errorf("%v: the answer has %s", k, absent)
				}
			}
			if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"loadout", "power.capacity_mw", "power.draw_mw"}) {
				t.Errorf("%v: not_known = %v", k, parts)
			}
			why, _ := notKnownEntry(t, got, "loadout")["why"].(string)
			if strings.Contains(why, "has not written") {
				t.Errorf("%v: the loadout is worded as not written yet: %q", k, why)
			}
		}
	})
	t.Run("with_modules_named", func(t *testing.T) {
		_, got := answerTo(t, fake(), shipLoadout, map[string]any{"ship_id": storedShipID, "modules": []string{"frame shift drive"}})
		rows := rowsOf(t, got, "modules")
		if len(rows) != 1 || rows[0]["modified_values"] == nil || rows[0]["power_mw"] != nil {
			t.Errorf("modules = %v, want the drive with its modified values and no power_mw", rows)
		}
		if got["ship_in_storage"] != true {
			t.Errorf("ship_in_storage = %v, want true", got["ship_in_storage"])
		}
	})
	t.Run("a_name_no_journal_gives", func(t *testing.T) {
		v := storedLoadoutView()
		v.Ship.Name, v.Ship.Ident = commander.Opt[string]{}, commander.Opt[string]{}
		_, got := answerTo(t, &fakeTracker{shipLoadout: v}, shipLoadout, map[string]any{"ship_id": storedShipID})
		for _, part := range []string{"ship.name", "ship.ident"} {
			e := notKnownEntry(t, got, part)
			if e["why"] != storedNameWhy {
				t.Errorf("%s why = %q, want %q", part, e["why"], storedNameWhy)
			}
			if h, _ := e["how_to_get_it"].(string); !strings.Contains(h, "with the ship's loadout") {
				t.Errorf("%s how = %q, want the ship's own action", part, h)
			}
		}
		// The ship flown just after a swap keeps its own why.
		flown := flownByID()
		flown.Ship.Name = commander.Opt[string]{}
		_, got = answerTo(t, &fakeTracker{shipLoadout: flown}, shipLoadout, map[string]any{"ship_id": 3})
		if e := notKnownEntry(t, got, "ship.name"); e["why"] != "The game has not written it yet." {
			t.Errorf("the ship flown's name why = %q, want it not written yet", e["why"])
		}
	})
	t.Run("not_the_players_is_refused", func(t *testing.T) {
		f := &fakeTracker{shipLoadout: refusedView(commander.NotThePlayersShip)}
		if got := errorTextOf(t, f, shipLoadout, map[string]any{"ship_id": 12345}); got != notThePlayersText(12345) {
			t.Errorf("refusal = %q\nwant %q", got, notThePlayersText(12345))
		}
	})
	t.Run("cannot_be_told_is_refused", func(t *testing.T) {
		f := &fakeTracker{shipLoadout: refusedView(commander.ShipCannotBeTold)}
		if got := errorTextOf(t, f, shipLoadout, map[string]any{"ship_id": 0}); got != cannotBeToldText(0) {
			t.Errorf("refusal = %q\nwant %q", got, cannotBeToldText(0))
		}
	})
}

// TestOneMappingForEveryShip checks that a stored ship's answer differs from
// the ship flown's answer of the same ship and loadout only as the plan says:
// ship_in_storage, no draw in power, no module's power_mw, and the draw's
// entry of not_known. It asks with every argument that shapes the answer.
func TestOneMappingForEveryShip(t *testing.T) {
	strip := func(got map[string]any) map[string]any {
		out := maps.Clone(got)
		delete(out, "ship_in_storage")
		if p, ok := out["power"].(map[string]any); ok {
			p = maps.Clone(p)
			for _, f := range []string{"draw_mw", "draw_retracted_mw", "draw_as_of", "draw_is_stale"} {
				delete(p, f)
			}
			out["power"] = p
		}
		if rows, ok := out["modules"].([]any); ok {
			var kept []any
			for _, r := range rows {
				row := maps.Clone(r.(map[string]any))
				delete(row, "power_mw")
				kept = append(kept, row)
			}
			out["modules"] = kept
		}
		if nk, ok := out["not_known"].([]any); ok {
			var kept []any
			for _, e := range nk {
				if e.(map[string]any)["part"] != "power.draw_mw" {
					kept = append(kept, e)
				}
			}
			out["not_known"] = kept
		}
		return out
	}
	for _, args := range []map[string]any{
		{}, {"modules": []string{"frame shift drive", "MediumHardpoint3"}}, {"engineering": "engineered"}, {"engineering": "not_engineered"},
	} {
		flown := ammunitionView()
		flown.Whose = commander.TheShipFlown
		flown.Loadout.Figures.Rebuy = commander.Some(int64(0))
		flown.Loadout.ModulesChangedAt = changedAt
		stored := asStored(flown)
		stored.Loadout.Modules[2].OnKnown = commander.NotKnownSinceAChange
		flown.Loadout.Modules[2].OnKnown = commander.NotKnownSinceAChange

		withID := maps.Clone(args)
		withID["ship_id"] = 3
		_, f := answerTo(t, &fakeTracker{shipLoadout: flown}, shipLoadout, withID)
		_, s := answerTo(t, &fakeTracker{shipLoadout: stored}, shipLoadout, withID)
		if s["ship_in_storage"] != true || f["ship_in_storage"] != nil {
			t.Errorf("%v: ship_in_storage is %v stored and %v flown", args, s["ship_in_storage"], f["ship_in_storage"])
		}
		if !slices.Contains(notKnownParts(t, s), "power.draw_mw") {
			t.Errorf("%v: the stored ship's not_known does not list the draw", args)
		}
		if !reflect.DeepEqual(strip(f), strip(s)) {
			t.Errorf("%v: the answers differ in more than the plan allows:\nflown  %v\nstored %v", args, strip(f), strip(s))
		}
	}
}

// TestPowerOfAShipInStorageIsNotKnown checks that a draw commander holds as
// NotTheShipFlown is left out of power, with no module's figure and no
// warning, and that not_known words it word for word, with the draw's own
// action.
func TestPowerOfAShipInStorageIsNotKnown(t *testing.T) {
	e := drawLeftOut(t, commander.NotTheShipFlown)
	if e["why"] != storedDrawWhy {
		t.Errorf("why = %q, want %q", e["why"], storedDrawWhy)
	}
	_, got := answerTo(t, &fakeTracker{shipLoadout: storedLoadoutView()}, shipLoadout, map[string]any{"ship_id": storedShipID})
	if ws, _ := got["warnings"].([]any); len(ws) != 0 {
		t.Errorf("warnings = %v, want none", ws)
	}
}

// storedInputsView is what a plan for the ship in storage starts from: the
// player's materials and engineers of planInputsView, the stored ship, and
// its loadout, whose drive has FSD_LongRange at grade 4, a quarter done.
func storedInputsView() commander.EngineeringInputsView {
	v := planInputsView()
	v.Whose = commander.ShipInStorage
	v.Ship = storedShip()
	v.Loadout.ShipID, v.Loadout.AsOf = storedShipID, storedLoadoutAt
	v.Loadout.Modules = slices.Clone(v.Loadout.Modules)
	drive := engineered("FSD_LongRange", 4, 0.25)
	drive.Values = nil
	v.Loadout.Modules[1].Engineering = drive
	return v
}

// flownInputsByID is planInputsView as EngineeringInputsOfShip gives it for
// the ship flown's id, with the ship's name and ident given.
func flownInputsByID() commander.EngineeringInputsView {
	v := planInputsView()
	v.Whose = commander.TheShipFlown
	v.Ship.Name, v.Ship.Ident = commander.Some("Example Wanderer"), commander.Some("EX-02")
	return v
}

func TestEngineeringPlanOfAShip(t *testing.T) {
	fake := func() *fakeTracker { return &fakeTracker{inputs: planInputsView(), shipInputs: storedInputsView()} }
	plan := func(id any) map[string]any {
		args := map[string]any{"entries": []any{ep1Entry()}}
		if id != nil {
			args["ship_id"] = id
		}
		return args
	}

	t.Run("asks_by_id", func(t *testing.T) {
		asked, ids := askedOf(t, fake(), engineeringPlan, plan(storedShipID))
		if !slices.Equal(asked, []string{"engineering_inputs_of_ship"}) || !slices.Equal(ids, []commander.ShipID{storedShipID}) {
			t.Errorf("asked %v by %v, want engineering_inputs_of_ship once by %d", asked, ids, storedShipID)
		}
	})
	t.Run("zero_is_an_id", func(t *testing.T) {
		asked, ids := askedOf(t, fake(), engineeringPlan, plan(0))
		if !slices.Equal(asked, []string{"engineering_inputs_of_ship"}) || !slices.Equal(ids, []commander.ShipID{0}) {
			t.Errorf("asked %v by %v, want engineering_inputs_of_ship once by 0", asked, ids)
		}
	})
	t.Run("left_out_asks_as_before", func(t *testing.T) {
		asked, ids := askedOf(t, fake(), engineeringPlan, plan(nil))
		if !slices.Equal(asked, []string{"engineering_inputs"}) || len(ids) != 0 {
			t.Errorf("asked %v by %v, want engineering_inputs once by no id", asked, ids)
		}
		args := plan(nil)
		args["ship_id"] = nil
		if asked, _ := askedOf(t, fake(), engineeringPlan, args); !slices.Equal(asked, []string{"engineering_inputs"}) {
			t.Errorf("a null ship_id asked %v, want engineering_inputs", asked)
		}
		_, got := answerTo(t, fake(), engineeringPlan, plan(nil))
		for _, absent := range []string{"loadout_as_of", "ship_in_storage"} {
			if _, ok := got[absent]; ok {
				t.Errorf("the answer without ship_id has %s", absent)
			}
		}
		if want := map[string]any{"type": "Asp Explorer", "id": 3.0}; !reflect.DeepEqual(got["ship"], want) {
			t.Errorf("ship = %v, want the ship flown by type and id alone, %v", got["ship"], want)
		}
	})
	t.Run("fitted_module_is_of_that_ship", func(t *testing.T) {
		_, stored := answerTo(t, fake(), engineeringPlan, plan(storedShipID))
		_, flown := answerTo(t, fake(), engineeringPlan, plan(nil))
		start := func(got map[string]any) map[string]any { return objectOf(t, rowsOf(t, got, "entries")[0], "starts_at") }
		if s := start(stored); s["grade"] != 4.0 || s["progress_percent"] != 25.0 || s["from"] != "loadout" {
			t.Errorf("the stored ship's entry starts at %v, want grade 4, 25%%, from its loadout", s)
		}
		if s := start(flown); s["grade"] != 3.0 {
			t.Errorf("the ship flown's entry starts at %v, want grade 3", s)
		}
	})
	t.Run("gives_ship_and_loadout_as_of", func(t *testing.T) {
		_, got := answerTo(t, fake(), engineeringPlan, plan(storedShipID))
		want := map[string]any{"type": "Type-6 Transporter", "type_code": "type6", "name": "Made Up Hauler", "ident": "EX-11", "id": float64(storedShipID)}
		if !reflect.DeepEqual(got["ship"], want) {
			t.Errorf("ship = %v, want %v", got["ship"], want)
		}
		if got["loadout_as_of"] != timestamp(storedLoadoutAt) || got["ship_in_storage"] != true {
			t.Errorf("loadout_as_of %v, ship_in_storage %v; want the stored loadout's time and true", got["loadout_as_of"], got["ship_in_storage"])
		}
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none", parts)
		}
	})
	t.Run("the_ship_flown_by_its_id", func(t *testing.T) {
		_, byID := answerTo(t, &fakeTracker{shipInputs: flownInputsByID()}, engineeringPlan, plan(3))
		_, plain := answerTo(t, &fakeTracker{inputs: flownInputsByID()}, engineeringPlan, plan(nil))
		if byID["ship_in_storage"] != nil || byID["loadout_as_of"] != timestamp(planLoadoutAt) {
			t.Errorf("ship_in_storage %v, loadout_as_of %v; want none and the loadout's time", byID["ship_in_storage"], byID["loadout_as_of"])
		}
		if s, _ := byID["ship"].(map[string]any); s["id"] != 3.0 || s["name"] != "Example Wanderer" {
			t.Errorf("ship = %v, want the ship flown", byID["ship"])
		}
		if want := map[string]any{"type": "Asp Explorer", "id": 3.0}; !reflect.DeepEqual(plain["ship"], want) {
			t.Errorf("without ship_id, ship = %v, want its type and id alone, %v", plain["ship"], want)
		}
		delete(plain, "ship")
		for _, k := range []string{"ship", "loadout_as_of"} {
			delete(byID, k)
		}
		if !reflect.DeepEqual(byID, plain) {
			t.Errorf("the plan by the ship flown's id is\n%v\nwant the plan without ship_id\n%v", byID, plain)
		}
	})
	t.Run("loadout_not_known_with_a_fitted_module", func(t *testing.T) {
		v := storedInputsView()
		v.Loadout = commander.Loadout{Known: commander.NotInJournals}
		_, got := answerTo(t, &fakeTracker{shipInputs: v}, engineeringPlan, plan(storedShipID))
		if _, ok := got["entries"]; ok {
			t.Errorf("the answer has entries with no loadout")
		}
		if got["ship"] == nil || got["ship_in_storage"] != true || got["loadout_as_of"] != nil {
			t.Errorf("ship %v, ship_in_storage %v, loadout_as_of %v; want the ship, true, none", got["ship"], got["ship_in_storage"], got["loadout_as_of"])
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"loadout"}) {
			t.Errorf("not_known = %v, want the loadout once", parts)
		}
	})
	t.Run("loadout_not_known_with_kinds_only", func(t *testing.T) {
		v := storedInputsView()
		v.Loadout = commander.Loadout{Known: commander.BeyondLookBack}
		args := map[string]any{"ship_id": storedShipID, "entries": []any{rangeEntry()}}
		_, got := answerTo(t, &fakeTracker{shipInputs: v}, engineeringPlan, args)
		if len(rowsOf(t, got, "entries")) != 1 {
			t.Errorf("entries = %v, want the plan of the kind of module", got["entries"])
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"loadout"}) {
			t.Errorf("not_known = %v, want the loadout once", parts)
		}
	})
	t.Run("not_the_players_is_refused", func(t *testing.T) {
		v := commander.EngineeringInputsView{Meta: planInputsView().Meta, Whose: commander.NotThePlayersShip}
		// An entry that names nothing: the id is refused before it is
		// resolved.
		args := map[string]any{"ship_id": 77, "entries": []any{map[string]any{"blueprint": "Increased Range", "target_grade": 5, "fitted_module": "frame shift drivv"}}}
		if got := errorTextOf(t, &fakeTracker{shipInputs: v}, engineeringPlan, args); got != notThePlayersText(77) {
			t.Errorf("refusal = %q\nwant %q", got, notThePlayersText(77))
		}
	})
	t.Run("cannot_be_told_is_refused", func(t *testing.T) {
		v := commander.EngineeringInputsView{Meta: planInputsView().Meta, Whose: commander.ShipCannotBeTold}
		if got := errorTextOf(t, &fakeTracker{shipInputs: v}, engineeringPlan, plan(78)); got != cannotBeToldText(78) {
			t.Errorf("refusal = %q\nwant %q", got, cannotBeToldText(78))
		}
		// The plan is checked for an entry before the tracker is asked.
		f := &fakeTracker{shipInputs: v}
		if got := errorTextOf(t, f, engineeringPlan, map[string]any{"ship_id": 78, "entries": []any{}}); strings.Contains(got, "78") {
			t.Errorf("an empty plan was refused for its ship: %q", got)
		}
		if f.calls != 0 {
			t.Errorf("the tracker was asked %d times for an empty plan, want none", f.calls)
		}
	})
}

// TestMaterialTradePlanIsTheShipFlowns checks that material_trade takes no
// ship: its schema has no ship_id, a call that gives one is refused, and a
// plan is planned against what EngineeringInputs gives, never by an id.
func TestMaterialTradePlanIsTheShipFlowns(t *testing.T) {
	fake := &fakeTracker{inputs: tradeInputsView(), shipInputs: storedInputsView()}
	cs, _ := connect(t, fake)
	if _, ok := viewOf(t, listedTool(t, cs, materialTrade).InputSchema).Properties["ship_id"]; ok {
		t.Errorf("material_trade's schema has ship_id")
	}
	mcptest.Answer(t, callTool(t, cs, materialTrade, withPlan(tr1Args(), rangeEntry())))
	if !slices.Equal(fake.asked, []string{"engineering_inputs"}) || len(fake.ids) != 0 {
		t.Errorf("asked %v by %v, want engineering_inputs by no id", fake.asked, fake.ids)
	}
	args := withPlan(tr1Args(), rangeEntry())
	args["ship_id"] = storedShipID
	if res := callTool(t, cs, materialTrade, args); !res.IsError {
		t.Errorf("a call with ship_id was accepted: %s", mcptest.OnlyText(t, res))
	}
	if len(fake.ids) != 0 {
		t.Errorf("the tracker was asked by an id: %v", fake.ids)
	}
}

func TestTextsOfAnotherShip(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	exact := func(t *testing.T, what, got, want string) {
		t.Helper()
		if got != want {
			t.Errorf("%s = %q\nwant %q", what, got, want)
		}
	}

	t.Run("ship_loadout_description", func(t *testing.T) {
		d := listedTool(t, cs, shipLoadout).Description
		if !strings.HasPrefix(d, "Reports what is fitted to the ship the player flies in Elite Dangerous, or to the stored ship of ship_id: ") {
			t.Errorf("the description does not open with the stored ship of ship_id: %q", d)
		}
		if !strings.Contains(d, "the draw is left out and named in not_known. A stored ship gets no draw. ") {
			t.Errorf("the description does not say a stored ship gets no draw")
		}
		if strings.Contains(d, "Every module is listed by default") {
			t.Errorf("the description still holds the sentence the plan removes")
		}
		if len(d) >= 4000 {
			t.Errorf("the description has %d bytes, want under 4000", len(d))
		}
	})
	t.Run("ship_loadout_ship_id", func(t *testing.T) {
		exact(t, "ship_id", schemaTextAt(t, listedTool(t, cs, shipLoadout).InputSchema, "ship_id"),
			"The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to report that ship in place of the ship the player flies. "+
				"For a ship in storage the answer is its loadout as the game last wrote it, with every change the journal logged while it was flown since, "+
				"read from the journal files inside the server's look-back, or listed in not_known when they hold none: loadout_as_of says when the game wrote it, "+
				"ship_in_storage is true, and no power draw is given, because the game keeps one power file, ModulesInfo.json, written for the ship the player is aboard. "+
				"The id of the ship flown gives the same answer as leaving ship_id out. "+
				"An id that is not one of the player's ships, such as that of a ship that was sold, is refused, "+
				"and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id.")
	})
	t.Run("ship_loadout_ship", func(t *testing.T) {
		exact(t, "ship", schemaTextAt(t, listedTool(t, cs, shipLoadout).OutputSchema, "ship"),
			"The ship the answer is of: the ship the player flies, which stays the ship while the player is on foot, in the SRV, in a taxi or in a fighter; "+
				"or, with ship_id, the ship of that id.")
	})
	t.Run("ship_in_storage", func(t *testing.T) {
		exact(t, "ship_loadout's ship_in_storage", schemaTextAt(t, listedTool(t, cs, shipLoadout).OutputSchema, "ship_in_storage"),
			"Present, and true, only when the answer is of a ship in storage, named by ship_id. "+
				"Its loadout, when known, is as old as loadout_as_of and modules_changed_at say, and power gives no draw.")
	})
	t.Run("engineering_plan_description", func(t *testing.T) {
		d := listedTool(t, cs, engineeringPlan).Description
		const sentence = "With ship_id it plans for that ship; the ship's name and ident then leave the PC with the answer."
		if len(sentence) > 100 {
			t.Errorf("the sentence has %d bytes, want at most 100", len(sentence))
		}
		if !strings.Contains(d, "calls no outside service. "+sentence+" ") {
			t.Errorf("the description does not hold the sentence after the one on what it reads: %q", d)
		}
		if n := strings.Count(d, "ship_id"); n != 1 {
			t.Errorf("the description names ship_id %d times, want once, in the sentence", n)
		}
		if len(d) >= 4000 {
			t.Errorf("the description has %d bytes, want under 4000", len(d))
		}
	})
	t.Run("engineering_plan_ship_id", func(t *testing.T) {
		exact(t, "ship_id", schemaTextAt(t, listedTool(t, cs, engineeringPlan).InputSchema, "ship_id"),
			"The id of one of the player's ships, as stored_ships gives it in id and in flying.id, to plan for that ship in place of the ship the player flies: "+
				"every fitted_module of the plan is then a module of that ship, as the game last wrote its loadout, with every change the journal logged while it was flown since. "+
				"The ship of the answer then has its name and ident too, and the answer gives loadout_as_of, when that loadout is known, and ship_in_storage for a ship in storage. "+
				"The materials and the ranks with the engineers are the player's, whatever the ship. "+
				"An id that is not one of the player's ships, such as that of a ship that was sold, is refused, "+
				"and so is an id the server cannot place for want of the game's list of stored ships. Leave it out for the ship flown: 0 is a ship's id.")
	})
	t.Run("engineering_plan_properties", func(t *testing.T) {
		out := listedTool(t, cs, engineeringPlan).OutputSchema
		exact(t, "ship", schemaTextAt(t, out, "ship"), "The ship the plan is for: the ship of ship_id, or else the ship the player flies. "+
			"Given when ship_id was given or an entry names a fitted_module; a plan of module_kind entries alone uses no ship. "+
			"Without ship_id it holds type and id alone. Absent and listed in not_known when the ship is not known.")
		exact(t, "loadout_as_of", schemaTextAt(t, out, "loadout_as_of"),
			"When the game last wrote that ship's loadout, in UTC, RFC 3339. It writes the next one when the player leaves outfitting, boards the ship or logs in aboard it. "+
				"A fitted_module entry starts from the engineering of that loadout, with every change the journal logged since. "+
				"Present only when ship_id was given; absent and listed in not_known as loadout when the loadout is not known.")
		exact(t, "ship_in_storage", schemaTextAt(t, out, "ship_in_storage"), "Present, and true, only when the plan is for a ship in storage, named by ship_id.")
	})
	t.Run("fitted_module_names_the_plans_ship", func(t *testing.T) {
		for _, tc := range []struct {
			tool, list string
		}{{engineeringPlan, "entries"}, {materialTrade, "plan"}} {
			text := schemaTextAt(t, listedTool(t, cs, tc.tool).InputSchema, tc.list, "[]", "fitted_module")
			if !strings.HasPrefix(text, "A module fitted to the ship the plan is for, by its slot") || strings.Contains(text, "the ship the player flies") {
				t.Errorf("%s's fitted_module = %q, want it to name the ship the plan is for", tc.tool, text)
			}
		}
	})
	t.Run("plan_errors_name_the_plans_ship", func(t *testing.T) {
		fsd := func(field, word string) map[string]any {
			return map[string]any{"blueprint": "Increased Range", "target_grade": 5, field: word}
		}
		both := fsd("fitted_module", "frame shift drive")
		both["module_kind"] = "thrusters"
		for _, tc := range []struct {
			name  string
			entry map[string]any
			want  string
		}{
			{"both", both, "Give fitted_module for a module fitted to the ship the plan is for,"},
			{"neither", map[string]any{"blueprint": "Increased Range", "target_grade": 5}, "Give fitted_module for a module fitted to the ship the plan is for,"},
			{"no_name_close", fsd("fitted_module", "qqqqqqqqqqqq"),
				"Call ship_loadout, with the plan's ship_id if it has one, to see every module fitted, and name one as its row does."},
			{"close_names", fsd("fitted_module", "frame shift drivv"),
				"otherwise call ship_loadout, with the plan's ship_id if it has one, to see every module fitted."},
			{"not_fitted", fsd("fitted_module", "shield generator"),
				`no module fitted to the ship the plan is for is "shield generator". Call ship_loadout, with the plan's ship_id if it has one, to see every module fitted,`},
		} {
			for _, tool := range []string{engineeringPlan, materialTrade} {
				args := map[string]any{"entries": []any{tc.entry}}
				fake := &fakeTracker{inputs: planInputsView()}
				if tool == materialTrade {
					args = withPlan(tr1Args(), tc.entry)
					fake = &fakeTracker{inputs: tradeInputsView()}
				}
				text := errorTextOf(t, fake, tool, args)
				if !strings.Contains(text, tc.want) {
					t.Errorf("%s %s: %q lacks %q", tool, tc.name, text, tc.want)
				}
				if strings.Contains(text, "the ship the player flies") {
					t.Errorf("%s %s: %q names the ship the player flies", tool, tc.name, text)
				}
			}
		}
	})
	t.Run("material_trade", func(t *testing.T) {
		tool := listedTool(t, cs, materialTrade)
		if !strings.Contains(tool.Description, "kept_for_plan says how many are kept. That plan is for the ship the player flies: this tool takes no ship_id. ") {
			t.Errorf("the description does not say the plan is for the ship the player flies")
		}
		exact(t, "plan", schemaTextAt(t, tool.InputSchema, "plan"),
			"An engineering plan for the ship the player flies, its entries as engineering_plan takes them: a fitted_module of it is a module of that ship, "+
				"and this tool takes no ship_id. No option then spends a material below what the plan needs. Left out, every material held may be spent.")
	})
}
