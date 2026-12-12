package scenarios_test

import (
	"encoding/json"
	"errors"
	"maps"
	"reflect"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/scenarios"
)

// shipFromFolder returns the scenarios whose live call takes its ship from
// the real journal folder, failing the test when there is none.
func shipFromFolder(t *testing.T) []scenarios.Scenario {
	t.Helper()
	var out []scenarios.Scenario
	for _, s := range scenarios.All() {
		if s.ShipFromFolder {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		t.Fatal("no scenario takes its ship from the folder")
	}
	return out
}

// shipList returns an answer of stored_ships as the live test decodes it,
// numbers as json.Number, with the ids of rows as the stored ships and
// flying as the ship flown; a nil flying leaves it out.
func shipList(flying any, rows ...any) map[string]any {
	answer := map[string]any{"ships": []any{}}
	for _, id := range rows {
		answer["ships"] = append(answer["ships"].([]any), map[string]any{"type": "Made Up", "id": id})
	}
	if flying != nil {
		answer["flying"] = map[string]any{"type": "Made Up", "id": flying}
	}
	return answer
}

// TestLiveArgs checks the rule by which a live call takes its ship from the
// real journal folder: the id of the first stored ship, or else of the ship
// flown, or else no ship_id, passed on whole, and never the hand-built
// folder's id; every other argument is the scenario's own.
func TestLiveArgs(t *testing.T) {
	scs := shipFromFolder(t)
	for _, s := range scs {
		if _, ok := s.Args["ship_id"]; !ok || s.Journals == "" || s.LiveCheck == nil {
			t.Fatalf("%s takes its ship from the folder, and has no hand-built ship_id, journal folder or LiveCheck", s.ID)
		}
	}
	// others returns s's arguments but ship_id.
	others := func(s scenarios.Scenario) map[string]any {
		out := maps.Clone(s.Args)
		delete(out, "ship_id")
		return out
	}
	// argsOf returns the live arguments of s for the answer, failing the
	// test on an error.
	argsOf := func(t *testing.T, s scenarios.Scenario, answer map[string]any) map[string]any {
		t.Helper()
		args, err := s.LiveArgs(answer)
		if err != nil {
			t.Fatalf("%s: LiveArgs: %v", s.ID, err)
		}
		return args
	}
	// checkID checks that args are s's own with ship_id want.
	checkID := func(t *testing.T, s scenarios.Scenario, args map[string]any, want uint64) {
		t.Helper()
		got, ok := args["ship_id"].(uint64)
		if !ok || got != want {
			t.Errorf("%s: ship_id = %#v, want the uint64 %d", s.ID, args["ship_id"], want)
		}
		rest := maps.Clone(args)
		delete(rest, "ship_id")
		if !reflect.DeepEqual(rest, others(s)) {
			t.Errorf("%s: the other arguments are %v, want the scenario's own %v", s.ID, rest, others(s))
		}
	}

	t.Run("first_stored_row", func(t *testing.T) {
		for _, s := range scs {
			// The largest id a uint64 holds, which a float64 would round.
			checkID(t, s, argsOf(t, s, shipList(json.Number("7"), json.Number("18446744073709551615"), json.Number("5"))), 18446744073709551615)
			checkID(t, s, argsOf(t, s, shipList(json.Number("7"), json.Number("9007199254740993"))), 9007199254740993)
			// An answer decoded with numbers as float64.
			checkID(t, s, argsOf(t, s, shipList(7.0, 4.0, 5.0)), 4)
		}
	})
	t.Run("an_id_of_zero", func(t *testing.T) {
		for _, s := range scs {
			checkID(t, s, argsOf(t, s, shipList(json.Number("7"), json.Number("0"))), 0)
			checkID(t, s, argsOf(t, s, shipList(json.Number("0"))), 0)
			checkID(t, s, argsOf(t, s, shipList(nil, 0.0)), 0)
		}
	})
	t.Run("no_stored_ship_takes_the_ship_flown", func(t *testing.T) {
		for _, s := range scs {
			checkID(t, s, argsOf(t, s, shipList(json.Number("7"))), 7)
			noList := shipList(json.Number("8"))
			delete(noList, "ships")
			checkID(t, s, argsOf(t, s, noList), 8)
		}
	})
	t.Run("no_ship_known_leaves_it_out", func(t *testing.T) {
		for _, s := range scs {
			for name, answer := range map[string]map[string]any{
				"no_ship":        shipList(nil),
				"empty":          {},
				"ships_not_list": {"ships": "Made Up"},
				// The ship flown is known and the journals have not given
				// its id: the tool leaves the id out, and no ship is named.
				"flying_without_an_id":    {"ships": []any{}, "flying": map[string]any{"type": "Made Up"}},
				"flying_alone_without_id": {"flying": map[string]any{"type": "Made Up"}},
			} {
				args := argsOf(t, s, answer)
				if !reflect.DeepEqual(args, others(s)) {
					t.Errorf("%s, %s: the arguments are %v, want the scenario's own without ship_id, %v", s.ID, name, args, others(s))
				}
			}
		}
	})
	t.Run("never_the_hand_built_id", func(t *testing.T) {
		for _, s := range scs {
			handBuilt := s.Args["ship_id"]
			for name, answer := range map[string]map[string]any{
				"a_stored_ship":  shipList(json.Number("7"), json.Number("99")),
				"the_ship_flown": shipList(json.Number("98")),
				"no_ship":        shipList(nil),
			} {
				args := argsOf(t, s, answer)
				if id, ok := args["ship_id"]; ok && reflect.DeepEqual(id, handBuilt) {
					t.Errorf("%s, %s: the live call names the hand-built folder's ship %v", s.ID, name, id)
				}
				if id, ok := args["ship_id"].(uint64); ok && (id == 99 || id == 98) {
					continue
				}
				if _, ok := args["ship_id"]; ok {
					t.Errorf("%s, %s: ship_id is %#v, which the answer did not give", s.ID, name, args["ship_id"])
				}
			}
			// The scenario's own arguments are not changed by it.
			if !reflect.DeepEqual(s.Args["ship_id"], handBuilt) {
				t.Errorf("%s: LiveArgs changed the scenario's own arguments", s.ID)
			}
		}
	})
	t.Run("an_id_that_is_no_whole_number_is_refused", func(t *testing.T) {
		for _, s := range scs {
			for name, answer := range map[string]map[string]any{
				"text":              shipList(nil, "MARKER-4"),
				"below_zero":        shipList(nil, json.Number("-4")),
				"below_zero_float":  shipList(nil, -4.0),
				"a_fraction":        shipList(nil, 4.5),
				"a_number_too_big":  shipList(nil, json.Number("18446744073709551616")),
				"a_float_too_big":   shipList(nil, 1e17),
				"a_row_without":     {"ships": []any{map[string]any{"type": "Made Up"}}},
				"a_row_not_object":  {"ships": []any{"MARKER-4"}},
				"flying_id_is_null": {"flying": map[string]any{"type": "Made Up", "id": nil}},
			} {
				args, err := s.LiveArgs(answer)
				if !errors.Is(err, scenarios.ErrNoLiveShipID) {
					t.Errorf("%s, %s: LiveArgs gave %v and %v, want ErrNoLiveShipID", s.ID, name, args, err)
					continue
				}
				if strings.Contains(err.Error(), "MARKER") || strings.Contains(err.Error(), "4") {
					t.Errorf("%s, %s: the error carries a value of the answer: %v", s.ID, name, err)
				}
			}
		}
	})
	t.Run("other_scenarios_keep_their_arguments", func(t *testing.T) {
		for _, s := range scenarios.All() {
			if s.ShipFromFolder {
				continue
			}
			args, err := s.LiveArgs(shipList(json.Number("7"), json.Number("99")))
			if err != nil || !reflect.DeepEqual(args, s.Args) {
				t.Errorf("%s: LiveArgs gave %v and %v, want the scenario's own %v", s.ID, args, err, s.Args)
			}
			if _, ok := args["ship_id"]; ok {
				t.Errorf("%s: a scenario that does not take its ship from the folder is given ship_id", s.ID)
			}
		}
	})
}

// TestShipListToolIsAState checks that the tool a live call asks first is a
// state tool, asked of a journal folder by a scenario with a LiveCheck, and
// never a search.
func TestShipListToolIsAState(t *testing.T) {
	state := false
	for _, s := range scenarios.All() {
		if s.Tool != scenarios.ShipListTool {
			continue
		}
		if s.HasSet() {
			t.Errorf("%s calls %s with a recorded set", s.ID, s.Tool)
		}
		if s.Journals != "" && s.LiveCheck != nil {
			state = true
		}
	}
	if !state {
		t.Errorf("no scenario asks %s of a journal folder with a LiveCheck", scenarios.ShipListTool)
	}
}
