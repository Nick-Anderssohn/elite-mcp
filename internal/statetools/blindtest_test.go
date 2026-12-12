package statetools_test

import (
	"encoding/json"
	"maps"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// TestTextsOfTheBlindTest checks the sentences the blind test of the tool
// descriptions asked for: each says what the server already does, and the
// tests named beside each hold the server to it.
func TestTextsOfTheBlindTest(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{})
	says := func(t *testing.T, text string, wants ...string) {
		t.Helper()
		lower := strings.ToLower(text)
		for _, want := range wants {
			if !strings.Contains(lower, want) {
				t.Errorf("%q lacks %q", text, want)
			}
		}
	}

	// TestShipLoadoutFiguresComeWithAModulesFilter holds the server to it.
	// The sentence does not say the figures are in every answer: a figure
	// that is not known is left out, with or without a filter.
	t.Run("ship_loadout_figures", func(t *testing.T) {
		d := listedTool(t, cs, shipLoadout).Description
		says(t, d, "with modules, the jump range, masses, capacities and power come as without it")
		for _, never := range []string{"always", "every answer holds"} {
			if strings.Contains(strings.ToLower(d), never) {
				t.Errorf("the description says %q: a figure that is not known is left out", never)
			}
		}
	})

	// TestAWordForSeveralKinds/engineering_plan_fitted_module and
	// TestAKindsOwnName/engineering_plan_two_of_a_kind hold the server to
	// it; a slot is unique in a loadout.
	t.Run("fitted_module_is_one_module", func(t *testing.T) {
		for _, tc := range []struct {
			tool string
			path []string
		}{
			{engineeringPlan, []string{"entries", "[]", "fitted_module"}},
			{materialTrade, []string{"plan", "[]", "fitted_module"}},
		} {
			text := schemaTextAt(t, listedTool(t, cs, tc.tool).InputSchema, tc.path...)
			says(t, text, "the word must find one module", "one that finds several is refused with their slots", "a slot names one")
		}
	})

	// TestFlyingHoldsNoValue holds the server to it, and
	// TestShipLoadoutBuildsOutput/rebuy_cost holds ship_loadout to what the
	// sentence points at.
	t.Run("stored_ships_flying", func(t *testing.T) {
		says(t, listedTool(t, cs, storedShips).Description, "flying says which ship it is and gives no value for it",
			"the rebuy cost of the ship the player flies is in ship_loadout")
	})

	// TestCommanderStatusShowsNoBounty holds the server to it, and
	// fines_and_bounties is the tool it names. The sentence stands apart from
	// the words on the legal state, which do not change.
	t.Run("commander_status_bounty", func(t *testing.T) {
		d := listedTool(t, cs, commanderStatus).Description
		says(t, d, "a bounty or a fine on the player is not shown here; fines_and_bounties reports what the journal recorded of them.")
		if strings.Contains(d, "The amount of a bounty or a fine on the player is not shown") {
			t.Errorf("the description still says only that the amount is not shown: %s", d)
		}
		listedTool(t, cs, "fines_and_bounties")
		if _, legal, ok := strings.Cut(d, "legal_state is the game's own word"); !ok || strings.Contains(legal, "bounty") {
			t.Errorf("the sentence on a bounty stands among the words on the legal state: %s", d)
		}
	})
}

// shipFigures are the parts of ship_loadout's answer that are the ship's
// figures, apart from the modules listed.
var shipFigures = []string{
	"max_jump_range_ly", "unladen_mass_t", "cargo_capacity_t", "fuel_capacity_t", "fuel_reserve_t",
	"power", "loadout_as_of", "modules_changed_at", "rebuy_cost_cr", "rebuy_cost_note",
}

// TestShipLoadoutFiguresComeWithAModulesFilter checks that a modules filter
// leaves none of the ship's figures out: the jump range, masses, capacities
// and power of one view are the same with the filter and without, and so is
// what not_known says of a figure the game did not give.
func TestShipLoadoutFiguresComeWithAModulesFilter(t *testing.T) {
	someNotGiven := loadoutView()
	someNotGiven.Loadout.Figures.MaxJumpRange = commander.Opt[float64]{}
	someNotGiven.Loadout.Figures.CargoCapacity = commander.Opt[int]{}
	someNotGiven.Loadout.Figures.Rebuy = commander.Opt[int64]{}
	someNotGiven.Loadout.ModulesChangedAt = changedAt
	rebuyOfZero := loadoutView()
	rebuyOfZero.Loadout.Figures.Rebuy = commander.Some(int64(0))

	for name, v := range map[string]commander.LoadoutView{"every_figure": loadoutView(), "some_not_given": someNotGiven, "rebuy_cost_of_zero": rebuyOfZero} {
		t.Run(name, func(t *testing.T) {
			_, without := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
			figures := func(got map[string]any) map[string]any {
				out := map[string]any{}
				for _, f := range shipFigures {
					if value, ok := got[f]; ok {
						out[f] = value
					}
				}
				return out
			}
			figuresNotKnown := func(t *testing.T, got map[string]any) []string {
				var out []string
				for _, p := range notKnownParts(t, got) {
					if slices.Contains(shipFigures, p) {
						out = append(out, p)
					}
				}
				return out
			}
			if len(figures(without)) < 4 {
				t.Fatalf("the answer without a filter has the figures %v; the test checks too little", slices.Sorted(maps.Keys(figures(without))))
			}
			var filters []map[string]any
			for _, modules := range [][]string{{"frame shift drive"}, {"MediumHardpoint2"}, {"pulse laser", "power plant"}} {
				filters = append(filters, map[string]any{"modules": modules})
			}
			// An engineering filter leaves out no figure either.
			for _, e := range []string{"engineered", "not_engineered"} {
				filters = append(filters, map[string]any{"engineering": e})
			}
			for _, args := range filters {
				_, with := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, args)
				if !reflect.DeepEqual(figures(with), figures(without)) {
					t.Errorf("with %v the figures are\n%v\nwant, as without it,\n%v", args, figures(with), figures(without))
				}
				if a, b := figuresNotKnown(t, with), figuresNotKnown(t, without); !slices.Equal(a, b) {
					t.Errorf("with %v, not_known names the figures %v; without it, %v", args, a, b)
				}
			}
		})
	}
}

// propertyNames returns the name of every property of a schema, at every
// depth, each with its path.
func propertyNames(t *testing.T, schema any) []string {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	type node struct {
		Properties map[string]*node `json:"properties"`
		Items      *node            `json:"items"`
	}
	var root *node
	if err := json.Unmarshal(b, &root); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	var out []string
	var walk func(n *node, path string)
	walk = func(n *node, path string) {
		if n == nil {
			return
		}
		for name, p := range n.Properties {
			out = append(out, path+name)
			walk(p, path+name+".")
		}
		walk(n.Items, path+"[].")
	}
	walk(root, "")
	slices.Sort(out)
	return out
}

// keysOf returns every key of a decoded answer, at every depth, each with
// its path.
func keysOf(v any, path string) []string {
	var out []string
	switch v := v.(type) {
	case map[string]any:
		for k, e := range v {
			out = append(out, path+k)
			out = append(out, keysOf(e, path+k+".")...)
		}
	case []any:
		for _, e := range v {
			out = append(out, keysOf(e, path+"[].")...)
		}
	}
	return out
}

// namedFor returns the names of paths whose last part holds any of words.
func namedFor(paths []string, words ...string) []string {
	var out []string
	for _, p := range paths {
		last := strings.ToLower(p[strings.LastIndex(p, ".")+1:])
		for _, w := range words {
			if strings.Contains(last, w) {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// TestFlyingHoldsNoValue checks that flying of stored_ships names the ship
// the player flies and gives no value for it and no rebuy cost, and that a
// row of ships has its rebuy cost, rebuy_cost_cr, and its time,
// rebuy_as_of.
func TestFlyingHoldsNoValue(t *testing.T) {
	fake := &fakeTracker{ships: storedShipsView(listedShip(7, "python", "Made Up One", storedAt(station("Sol", "Abraham Lincoln", solMarket))))}
	cs, _ := connect(t, fake)
	props := propertyNames(t, listedTool(t, cs, storedShips).OutputSchema)

	var flying []string
	for _, p := range props {
		if rest, ok := strings.CutPrefix(p, "flying."); ok {
			flying = append(flying, rest)
		}
	}
	if len(flying) == 0 {
		t.Fatalf("flying has no property: %v", props)
	}
	if named := namedFor(flying, "value", "rebuy", "cost", "price", "credit", "_cr"); len(named) != 0 {
		t.Errorf("flying has properties named for a value: %v", named)
	}
	for _, want := range []string{"ships.[].rebuy_cost_cr", "ships.[].rebuy_as_of"} {
		if !slices.Contains(props, want) {
			t.Errorf("the answer has no property %s: %v", want, props)
		}
	}

	_, got := answerTo(t, fake, storedShips, map[string]any{})
	f, ok := got["flying"].(map[string]any)
	if !ok {
		t.Fatalf("flying = %v, want the ship the player flies", got["flying"])
	}
	if f["type"] != "Asp Explorer" {
		t.Errorf("flying = %v, want the ship the player flies", f)
	}
	if named := namedFor(keysOf(f, ""), "value", "rebuy", "cost", "price", "credit", "_cr"); len(named) != 0 {
		t.Errorf("flying holds %v, want no value", named)
	}
}

// TestCommanderStatusShowsNoBounty checks that no property of
// commander_status's answer is named for a bounty or a fine on the player.
func TestCommanderStatusShowsNoBounty(t *testing.T) {
	cs, _ := connect(t, &fakeTracker{view: knownView()})
	props := propertyNames(t, listedStatusTool(t, cs).OutputSchema)
	if len(props) < 10 {
		t.Fatalf("the answer has the properties %v; the test checks too little", props)
	}
	if named := namedFor(props, "bounty", "bounties", "fine"); len(named) != 0 {
		t.Errorf("the answer has properties named for a bounty or a fine: %v", named)
	}
	_, got := answerOf(t, knownView())
	if named := namedFor(keysOf(got, ""), "bounty", "bounties", "fine"); len(named) != 0 {
		t.Errorf("the answer holds %v, want nothing of a bounty or a fine", named)
	}
}
