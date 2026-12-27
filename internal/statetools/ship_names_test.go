package statetools_test

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// shipPartCase is one place an answer shows a ship: a tool, the view it is
// given with a ship's name and ident set, and where in the answer the ship
// is.
type shipPartCase struct {
	name string
	tool string
	// fake returns a fake whose view holds a ship with name and ident.
	fake func(name, ident commander.Opt[string]) *fakeTracker
	// part returns the ship's part of the answer.
	part func(t *testing.T, got map[string]any) map[string]any
	// prop is the property the part is listed under in not_known; "" for a
	// row, which lists nothing there.
	prop string
	// args are the arguments of the call; nil for none.
	args map[string]any
}

// call returns the arguments of the case's call.
func (c shipPartCase) call() map[string]any {
	if c.args == nil {
		return map[string]any{}
	}
	return c.args
}

// shipPartCases are the five places an answer shows a ship's name and ident.
func shipPartCases() []shipPartCase {
	object := func(prop string) func(t *testing.T, got map[string]any) map[string]any {
		return func(t *testing.T, got map[string]any) map[string]any {
			t.Helper()
			m, ok := got[prop].(map[string]any)
			if !ok {
				t.Fatalf("%s is %T, want an object: %v", prop, got[prop], got[prop])
			}
			return m
		}
	}
	return []shipPartCase{
		{
			name: "commander_status", tool: commanderStatus, prop: "ship", part: object("ship"),
			fake: func(name, ident commander.Opt[string]) *fakeTracker {
				v := knownView()
				v.Ship.Name, v.Ship.Ident = name, ident
				return &fakeTracker{view: v}
			},
		},
		{
			name: "ship_loadout", tool: shipLoadout, prop: "ship", part: object("ship"),
			fake: func(name, ident commander.Opt[string]) *fakeTracker {
				v := loadoutView()
				v.Ship.Name, v.Ship.Ident = name, ident
				return &fakeTracker{loadout: v}
			},
		},
		{
			name: "engineering_plan_ship", tool: engineeringPlan, prop: "ship", part: object("ship"),
			args: map[string]any{"ship_id": 3, "entries": []any{ep1Entry()}},
			fake: func(name, ident commander.Opt[string]) *fakeTracker {
				v := flownInputsByID()
				v.Ship.Name, v.Ship.Ident = name, ident
				return &fakeTracker{shipInputs: v}
			},
		},
		{
			name: "stored_ships_flying", tool: storedShips, prop: "flying", part: object("flying"),
			fake: func(name, ident commander.Opt[string]) *fakeTracker {
				v := storedShipsView(listedShip(4, "type6", "Made Up", atHutton))
				v.Flying.Name, v.Flying.Ident = name, ident
				return &fakeTracker{ships: v}
			},
		},
		{
			name: "stored_ships_row", tool: storedShips,
			part: func(t *testing.T, got map[string]any) map[string]any {
				t.Helper()
				return rowWith(t, rowsOf(t, got, "ships"), "id", 4.0)
			},
			fake: func(name, ident commander.Opt[string]) *fakeTracker {
				sh := listedShip(4, "type6", "", atHutton)
				sh.Name, sh.Ident = name, ident
				return &fakeTracker{ships: storedShipsView(sh)}
			},
		},
	}
}

// TestShipWithNoName checks that an answer leaves out the name of a ship
// that has none and lists nothing for it, lists a name that is not known,
// shows a name the ship has, and never holds a name or an ident that is
// empty or only spaces. A row of stored_ships lists nothing in not_known.
func TestShipWithNoName(t *testing.T) {
	none := commander.Opt[string]{}
	for _, c := range shipPartCases() {
		t.Run(c.name, func(t *testing.T) {
			listed := func(t *testing.T, got map[string]any, field string) bool {
				t.Helper()
				return c.prop != "" && slices.Contains(notKnownParts(t, got), c.prop+"."+field)
			}
			t.Run("no_name", func(t *testing.T) {
				// commander holds a ship with no name as a name given and
				// empty; a name of spaces is shown as none all the same.
				for _, empty := range []string{"", " ", "   "} {
					_, got := answerTo(t, c.fake(commander.Some(empty), commander.Some("EX-01")), c.tool, c.call())
					ship := c.part(t, got)
					if v, ok := ship["name"]; ok {
						t.Errorf("name %q: the answer holds a name, %#v, for a ship with none", empty, v)
					}
					if listed(t, got, "name") {
						t.Errorf("name %q: not_known lists %s.name for a ship with no name: %v", empty, c.prop, notKnownParts(t, got))
					}
					if ship["ident"] != "EX-01" {
						t.Errorf("name %q: ident = %#v, want EX-01", empty, ship["ident"])
					}
					if c.prop != "" && len(notKnownParts(t, got)) != 0 {
						t.Errorf("name %q: not_known = %v, want empty", empty, notKnownParts(t, got))
					}
				}
			})
			t.Run("name_not_known", func(t *testing.T) {
				// A name the journals have not given, and an ident that is
				// given and empty, which commander never holds: neither is
				// shown, and a part lists both.
				for _, ident := range []commander.Opt[string]{none, commander.Some(""), commander.Some(" ")} {
					_, got := answerTo(t, c.fake(none, ident), c.tool, c.call())
					ship := c.part(t, got)
					for _, field := range []string{"name", "ident"} {
						if v, ok := ship[field]; ok {
							t.Errorf("ident %+v: the answer holds a %s, %#v, the journals have not given", ident, field, v)
						}
					}
					if c.prop == "" {
						if parts := notKnownParts(t, got); len(parts) != 0 {
							t.Errorf("ident %+v: not_known = %v for a row, want empty", ident, parts)
						}
						continue
					}
					for _, field := range []string{"name", "ident"} {
						if !listed(t, got, field) {
							t.Errorf("ident %+v: not_known does not list %s.%s: %v", ident, c.prop, field, notKnownParts(t, got))
						}
					}
				}
			})
			t.Run("named", func(t *testing.T) {
				_, got := answerTo(t, c.fake(commander.Some(" Made Up "), commander.Some("EX-01")), c.tool, c.call())
				ship := c.part(t, got)
				if ship["name"] != " Made Up " || ship["ident"] != "EX-01" {
					t.Errorf("name %#v, ident %#v; want both as the journal wrote them", ship["name"], ship["ident"])
				}
				if listed(t, got, "name") || listed(t, got, "ident") {
					t.Errorf("not_known = %v, want neither the name nor the ident", notKnownParts(t, got))
				}
			})
		})
	}
}

// TestShipTextsSayWhatANameAndAnIdentAre checks that each tool that shows a
// ship's name and ident says in its description that a ship the player has
// not named has no name in the answer; that the schema text of name says so
// too and when a name is listed in not_known instead; that the schema text of
// ident says it is the player's own or the one the game gave the ship; and
// that no text of the tool says the player chose or gave the ident.
func TestShipTextsSayWhatANameAndAnIdentAre(t *testing.T) {
	for _, c := range []struct {
		name string
		fake *fakeTracker
		// ships are the paths of the objects that hold a name and an
		// ident; listed says whether a part lists its name in not_known.
		ships []shipPath
		// schemaOnly is true for a tool whose description does not say
		// that a ship the player has not named has no name: engineering_plan
		// shows a ship's name only with ship_id, and its description may grow
		// by one sentence alone for it, so the schema text of ship.name says
		// it.
		schemaOnly bool
	}{
		{commanderStatus, &fakeTracker{view: knownView()}, []shipPath{{[]string{"ship"}, true}}, false},
		{shipLoadout, &fakeTracker{loadout: loadoutView()}, []shipPath{{[]string{"ship"}, true}}, false},
		{engineeringPlan, &fakeTracker{inputs: planInputsView()}, []shipPath{{[]string{"ship"}, true}}, true},
		{storedShips, &fakeTracker{ships: storedShipsView()}, []shipPath{{[]string{"flying"}, true}, {[]string{"ships", "[]"}, false}}, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			cs, _ := connect(t, c.fake)
			tool := listedTool(t, cs, c.name)
			d := strings.ToLower(tool.Description)
			if !c.schemaOnly && !strings.Contains(d, "a ship the player has not named has no name in the answer") {
				t.Errorf("the description does not say that a ship the player has not named has no name in the answer")
			}
			texts := map[string]string{"description": d}
			for _, p := range c.ships {
				at := strings.Join(p.path, ".")
				name := strings.ToLower(schemaTextAt(t, tool.OutputSchema, append(slices.Clone(p.path), "name")...))
				ident := strings.ToLower(schemaTextAt(t, tool.OutputSchema, append(slices.Clone(p.path), "ident")...))
				texts[at+".name"], texts[at+".ident"] = name, ident
				if !strings.Contains(name, "absent when the player has not named the ship") {
					t.Errorf("the text of %s.name does not say it is absent when the player has not named the ship: %s", at, name)
				}
				if p.listed && !strings.Contains(name, "listed in not_known when the journal has not given it") {
					t.Errorf("the text of %s.name does not say when it is listed in not_known: %s", at, name)
				}
				if !p.listed && !strings.Contains(name, "lists nothing in not_known") {
					t.Errorf("the text of %s.name does not say a row lists nothing in not_known: %s", at, name)
				}
				if !strings.Contains(ident, "the player's own, or the one the game gave the ship") {
					t.Errorf("the text of %s.ident does not say what an ident is: %s", at, ident)
				}
			}
			for where, text := range texts {
				for _, gone := range []string{
					"which the player chose", "ident the player gave", "idents the player gave", "name and ident the player gave",
					"the player chose the ident", "player gave the ship", "empty when it has none",
				} {
					if strings.Contains(text, gone) {
						t.Errorf("the %s says %q", where, gone)
					}
				}
			}
			for _, p := range c.ships {
				at := strings.Join(p.path, ".")
				for _, gone := range []string{"chose", "player gave"} {
					if strings.Contains(texts[at+".ident"], gone) {
						t.Errorf("the text of %s.ident says %q: the player may not have chosen the ident", at, gone)
					}
				}
			}
		})
	}
}

// shipPath is where in an output schema an object with a ship's name and
// ident is, and whether its name is listed in not_known when not given.
type shipPath struct {
	path   []string
	listed bool
}

// schemaTextAt returns the schema text of the property at path in a tool's
// output schema, each step a property's name or "[]" for a list's items, and
// fails the test when there is none.
func schemaTextAt(t *testing.T, schema any, path ...string) string {
	t.Helper()
	b, err := json.Marshal(schema)
	if err != nil {
		t.Fatalf("marshal schema: %v", err)
	}
	type node struct {
		Description string           `json:"description"`
		Properties  map[string]*node `json:"properties"`
		Items       *node            `json:"items"`
	}
	var n *node
	if err := json.Unmarshal(b, &n); err != nil {
		t.Fatalf("decode schema: %v", err)
	}
	for _, step := range path {
		switch {
		case n == nil:
		case step == "[]":
			n = n.Items
		default:
			n = n.Properties[step]
		}
	}
	if n == nil || n.Description == "" {
		t.Fatalf("the output schema has no text at %s", strings.Join(path, "."))
	}
	return n.Description
}
