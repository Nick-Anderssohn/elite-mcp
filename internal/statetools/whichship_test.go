package statetools_test

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
)

// The tests of which ship an answer says its figures are of: by type and id
// alone in ship_cargo, in material_trade and in engineering_plan without
// ship_id, and never by the ship's name or ident there, which are personal
// values.

// shortShip is what an answer gives of the views' ship flown, by type and id
// alone.
func shortShip() map[string]any { return map[string]any{"type": "Asp Explorer", "id": 3.0} }

// wantShortShip fails the test unless ship is exactly the type and id of the
// views' ship flown.
func wantShortShip(t *testing.T, got map[string]any) {
	t.Helper()
	if !reflect.DeepEqual(got["ship"], shortShip()) {
		t.Errorf("ship = %v, want exactly %v", got["ship"], shortShip())
	}
}

// markedShip is the views' ship flown with a marked name and ident.
func markedShip() commander.ShipIdentity {
	return commander.ShipIdentity{
		Known: commander.KnownYes, TypeCode: "asp", TypeName: "Asp Explorer",
		ID: commander.Some(commander.ShipID(3)), Name: commander.Some("MARKEDNAME"), Ident: commander.Some("MARKEDIDENT"),
	}
}

// noNameOrIdent fails the test when an answer holds the marked name or ident
// anywhere, or speaks of either in not_known.
func noNameOrIdent(t *testing.T, text string, got map[string]any) {
	t.Helper()
	for _, marker := range []string{"MARKEDNAME", "MARKEDIDENT"} {
		if strings.Contains(text, marker) {
			t.Errorf("the answer holds %s: %s", marker, text)
		}
	}
	for _, part := range notKnownParts(t, got) {
		if part == "ship.name" || part == "ship.ident" {
			t.Errorf("not_known lists %s, which the answer never has", part)
		}
	}
}

// wantShipNotKnown fails the test unless the answer has no ship and lists it
// in not_known, in ship_loadout's words.
func wantShipNotKnown(t *testing.T, got map[string]any, k commander.Known) {
	t.Helper()
	requireAbsent(t, got, "ship")
	v := loadoutView()
	v.Ship = commander.ShipIdentity{Known: k}
	_, loadout := answerTo(t, &fakeTracker{loadout: v}, shipLoadout, map[string]any{})
	if e, want := notKnownEntry(t, got, "ship"), notKnownEntry(t, loadout, "ship"); !reflect.DeepEqual(e, want) {
		t.Errorf("not_known's ship = %v, want ship_loadout's %v", e, want)
	}
}

func TestEngineeringPlanSaysWhichShip(t *testing.T) {
	inputs := func(ship commander.ShipIdentity) commander.EngineeringInputsView {
		v := planInputsView()
		v.Ship = ship
		return v
	}
	ask := func(t *testing.T, v commander.EngineeringInputsView, entries ...any) (string, map[string]any) {
		t.Helper()
		text, got := planAnswer(t, v, entries...)
		requireAbsent(t, got, "loadout_as_of", "ship_in_storage")
		return text, got
	}

	t.Run("a_fitted_module", func(t *testing.T) {
		_, got := ask(t, inputs(markedShip()), ep1Entry())
		wantShortShip(t, got)
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none", parts)
		}
	})
	t.Run("a_fitted_module_and_a_kind", func(t *testing.T) {
		_, got := ask(t, inputs(markedShip()), rangeEntry(), ep1Entry())
		wantShortShip(t, got)
	})
	t.Run("kinds_alone", func(t *testing.T) {
		for _, ship := range []commander.ShipIdentity{markedShip(), {Known: commander.NotInJournals}} {
			_, got := ask(t, inputs(ship), rangeEntry(), kindTo(3))
			requireAbsent(t, got, "ship")
			if parts := notKnownParts(t, got); len(parts) != 0 {
				t.Errorf("not_known = %v, want none: the plan uses no ship", parts)
			}
		}
	})
	t.Run("with_ship_id", func(t *testing.T) {
		v := inputs(markedShip())
		v.Whose = commander.TheShipFlown
		want := map[string]any{"type": "Asp Explorer", "type_code": "asp", "name": "MARKEDNAME", "ident": "MARKEDIDENT", "id": 3.0}
		for _, entry := range []map[string]any{ep1Entry(), rangeEntry()} {
			_, got := answerTo(t, &fakeTracker{shipInputs: v}, engineeringPlan, map[string]any{"ship_id": 3, "entries": []any{entry}})
			if !reflect.DeepEqual(got["ship"], want) {
				t.Errorf("ship = %v, want the five properties %v", got["ship"], want)
			}
		}
	})
	t.Run("never_a_name_or_an_ident", func(t *testing.T) {
		text, got := ask(t, inputs(markedShip()), ep1Entry(), rangeEntry())
		noNameOrIdent(t, text, got)
	})
	t.Run("no_name_and_no_ident_given", func(t *testing.T) {
		ship := markedShip()
		ship.Name, ship.Ident = commander.Opt[string]{}, commander.Opt[string]{}
		text, got := ask(t, inputs(ship), ep1Entry())
		wantShortShip(t, got)
		noNameOrIdent(t, text, got)
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none", parts)
		}
	})
	t.Run("ship_not_known", func(t *testing.T) {
		for _, k := range []commander.Known{commander.NotInJournals, commander.NotWrittenYet} {
			v := inputs(commander.ShipIdentity{Known: k})
			v.Loadout = commander.Loadout{Known: k}
			_, got := ask(t, v, ep1Entry())
			wantShipNotKnown(t, got, k)
			if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"ship", "loadout"}) {
				t.Errorf("not_known = %v, want the ship and the loadout, each once", parts)
			}
		}
	})
	t.Run("loadout_not_known", func(t *testing.T) {
		v := inputs(markedShip())
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got := ask(t, v, ep1Entry())
		wantShortShip(t, got)
		requireAbsent(t, got, "entries")
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"loadout"}) {
			t.Errorf("not_known = %v, want the loadout alone", parts)
		}
	})
	t.Run("no_id", func(t *testing.T) {
		ship := markedShip()
		ship.ID = commander.Opt[commander.ShipID]{}
		_, got := ask(t, inputs(ship), ep1Entry())
		if want := map[string]any{"type": "Asp Explorer"}; !reflect.DeepEqual(got["ship"], want) {
			t.Errorf("ship = %v, want its type alone, %v", got["ship"], want)
		}
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"ship.id"}) {
			t.Errorf("not_known = %v, want ship.id alone", parts)
		}
		if e := notKnownEntry(t, got, "ship.id"); e["why"] == "" || !strings.Contains(e["how_to_get_it"].(string), "with the ship's loadout") {
			t.Errorf("not_known's ship.id = %v, want why, and the ship's own action", e)
		}
	})
}

func TestMaterialTradeSaysWhichShip(t *testing.T) {
	inputs := func(ship commander.ShipIdentity) commander.EngineeringInputsView {
		v := rheniumInputs()
		v.Ship = ship
		return v
	}

	t.Run("no_plan", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{materials: tradeView(tradeHoldings()...)}, materialTrade, tr1Args())
		requireAbsent(t, got, "ship")
		if parts := notKnownParts(t, got); len(parts) != 0 {
			t.Errorf("not_known = %v, want none", parts)
		}
	})
	t.Run("kinds_alone", func(t *testing.T) {
		for _, ship := range []commander.ShipIdentity{markedShip(), {Known: commander.NotInJournals}} {
			_, got := answerTo(t, &fakeTracker{inputs: inputs(ship)}, materialTrade, withPlan(rheniumArgs(), rangeEntry()))
			requireAbsent(t, got, "ship")
			if parts := notKnownParts(t, got); len(parts) != 0 {
				t.Errorf("not_known = %v, want none: the plan uses no ship", parts)
			}
		}
	})
	t.Run("a_fitted_module", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{inputs: inputs(markedShip())}, materialTrade, withPlan(rheniumArgs(), rangeEntry(), ep1Entry()))
		wantShortShip(t, got)
		if got["target"] == nil {
			t.Errorf("the answer has no trade: %v", got)
		}
	})
	t.Run("loadout_not_known", func(t *testing.T) {
		v := inputs(markedShip())
		v.Loadout = commander.Loadout{Known: commander.NotWrittenYet}
		_, got := answerTo(t, &fakeTracker{inputs: v}, materialTrade, withPlan(rheniumArgs(), ep1Entry()))
		wantShortShip(t, got)
		requireAbsent(t, got, "target", "options", "options_ruled_out_by_plan")
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"loadout"}) {
			t.Errorf("not_known = %v, want the loadout alone", parts)
		}
	})
	t.Run("ship_not_known", func(t *testing.T) {
		_, got := answerTo(t, &fakeTracker{inputs: inputs(commander.ShipIdentity{Known: commander.NotWrittenYet})}, materialTrade, withPlan(rheniumArgs(), ep1Entry()))
		wantShipNotKnown(t, got, commander.NotWrittenYet)
	})
	t.Run("never_a_name_or_an_ident", func(t *testing.T) {
		nameless := markedShip()
		nameless.Name, nameless.Ident = commander.Opt[string]{}, commander.Opt[string]{}
		for _, ship := range []commander.ShipIdentity{markedShip(), nameless} {
			text, got := answerTo(t, &fakeTracker{inputs: inputs(ship)}, materialTrade, withPlan(rheniumArgs(), ep1Entry()))
			wantShortShip(t, got)
			noNameOrIdent(t, text, got)
		}
	})
}

func TestShipCargoSaysWhichShip(t *testing.T) {
	ask := func(t *testing.T, ship commander.ShipIdentity) (string, map[string]any) {
		t.Helper()
		v := cargoView()
		v.Ship = ship
		return answerTo(t, &fakeTracker{cargo: v}, shipCargo, map[string]any{})
	}

	t.Run("type_and_id", func(t *testing.T) {
		_, got := ask(t, markedShip())
		wantShortShip(t, got)
	})
	t.Run("a_type_the_journal_does_not_name", func(t *testing.T) {
		ship := markedShip()
		ship.TypeName = ""
		_, got := ask(t, ship)
		if want := map[string]any{"type": "asp", "id": 3.0}; !reflect.DeepEqual(got["ship"], want) {
			t.Errorf("ship = %v, want its code as its type, %v", got["ship"], want)
		}
	})
	t.Run("never_a_name_or_an_ident", func(t *testing.T) {
		nameless := markedShip()
		nameless.Name, nameless.Ident = commander.Opt[string]{}, commander.Opt[string]{}
		for _, ship := range []commander.ShipIdentity{markedShip(), nameless} {
			text, got := ask(t, ship)
			wantShortShip(t, got)
			noNameOrIdent(t, text, got)
		}
	})
	t.Run("ship_not_known", func(t *testing.T) {
		_, known := ask(t, markedShip())
		_, got := ask(t, commander.ShipIdentity{Known: commander.NotInJournals})
		wantShipNotKnown(t, got, commander.NotInJournals)
		if parts := notKnownParts(t, got); !slices.Equal(parts, []string{"ship"}) {
			t.Errorf("not_known = %v, want the ship alone", parts)
		}
		// Everything else is as with the ship known.
		for _, answer := range []map[string]any{known, got} {
			delete(answer, "ship")
			delete(answer, "not_known")
		}
		if !reflect.DeepEqual(got, known) {
			t.Errorf("the answer is\n%v\nwant the cargo as before\n%v", got, known)
		}
	})
}
