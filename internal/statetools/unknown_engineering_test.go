package statetools_test

import (
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// unknownEngineeringKinds returns the kinds of module whose engineering
// gamedata holds as not known, and fails the test when it holds none, so
// that each test below tests what it says.
func unknownEngineeringKinds(t *testing.T) []gamedata.ModuleGroup {
	t.Helper()
	kinds := gamedata.KindsOfUnknownEngineering()
	if len(kinds) == 0 {
		t.Fatal("gamedata holds no kind of module whose engineering is not known; the test needs one")
	}
	return kinds
}

// unknownEngineeringWords is the sentence every refusal of a kind whose
// engineering is not known holds, for the kind g.
func unknownEngineeringWords(t *testing.T, g gamedata.ModuleGroup) string {
	t.Helper()
	update, ok := gamedata.EngineeringNotKnown(g)
	if !ok {
		t.Fatalf("gamedata.EngineeringNotKnown(%q) is false; the kind is on its list", g)
	}
	return "The server's tables hold no engineer and no blueprint for the " + g.Name() +
		", which the game added in its update " + update + ", and the server does not know whether it can be engineered."
}

// saysNobodyWorksOnIt are words that say no engineer works on a kind of
// module, or that it cannot be engineered, or that it is removed or unknown:
// none of which the server knows of a kind whose engineering is not known.
var saysNobodyWorksOnIt = []string{
	"no engineer works", "no engineer offers", "cannot be engineered", "can't be engineered",
	"removed", "kind of module is named", "closest",
}

// checkNotSaid fails the test when text holds any of the words not, compared
// without regard to case.
func checkNotSaid(t *testing.T, what, text string, not []string) {
	t.Helper()
	for _, n := range not {
		if strings.Contains(strings.ToLower(text), strings.ToLower(n)) {
			t.Errorf("%s says %q: %s", what, n, text)
		}
	}
}

// TestEngineersAndAKindOfUnknownEngineering checks that engineers refuses,
// in offers, every kind of module whose engineering is not known, with the
// one sentence about it and before the tracker is asked; that the refusal
// does not say no engineer works on it, that it cannot be engineered, that
// the game removed it or that no kind has its name, and offers no closest
// names; and that no row of a named engineer, and neither description, says
// that nobody works on it.
func TestEngineersAndAKindOfUnknownEngineering(t *testing.T) {
	kinds := unknownEngineeringKinds(t)

	t.Run("offers_refused", func(t *testing.T) {
		for _, g := range kinds {
			name := g.Name()
			for _, word := range []string{name, strings.ToLower(name) + "s", strings.ReplaceAll(strings.ToLower(name), " ", "")} {
				fake := &fakeTracker{engineers: engineersView()}
				text := errorTextOf(t, fake, engineers, map[string]any{"offers": word})
				for _, want := range []string{unknownEngineeringWords(t, g), "Call again with another kind of module in offers, or without offers to see every engineer."} {
					if !strings.Contains(text, want) {
						t.Errorf("offers %q: the error lacks %q: %s", word, want, text)
					}
				}
				checkNotSaid(t, "offers "+word, text, saysNobodyWorksOnIt)
				if fake.calls != 0 {
					t.Errorf("offers %q: the tracker was asked %d times, want none", word, fake.calls)
				}
			}
		}
	})

	t.Run("no_row_lists_it", func(t *testing.T) {
		var all []string
		for _, e := range gamedata.AllEngineers() {
			if !e.OnFoot {
				all = append(all, e.Name)
			}
		}
		for start := 0; start < len(all); start += commander.MaxNamedEngineers {
			var names []any
			for _, n := range all[start:min(start+commander.MaxNamedEngineers, len(all))] {
				names = append(names, n)
			}
			text, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": names})
			for _, row := range rowsOf(t, got, "engineers") {
				for _, group := range offerGroupsOf(t, row) {
					for _, g := range kinds {
						if group == g.Name() {
							t.Errorf("%v works on the %s, which no source read settles", row["name"], g.Name())
						}
					}
				}
			}
			checkNotSaid(t, "the answer", text, []string{"no engineer works", "cannot be engineered"})
		}
	})

	t.Run("descriptions", func(t *testing.T) {
		cs, _ := connect(t, &fakeTracker{})
		for _, tool := range []string{engineers, engineeringPlan} {
			checkNotSaid(t, tool+"'s description", listedTool(t, cs, tool).Description, []string{"no engineer works", "cannot be engineered"})
		}
	})
}

// unknownEngineeringFitted is planInputsView with a module of every kind
// whose engineering is not known fitted, each in a slot of its own, and the
// slot of each by its kind.
func unknownEngineeringFitted(t *testing.T) (commander.EngineeringInputsView, map[gamedata.ModuleGroup]string) {
	t.Helper()
	v := planInputsView()
	slots := map[gamedata.ModuleGroup]string{}
	for _, m := range []struct{ slot, code string }{
		{"TinyHardpoint1", "hpt_scanjammer"},
		{"TinyHardpoint2", "hpt_manifestscanneutraliser"},
		{"SmallHardpoint1", "hpt_fsddestabiliserminelauncher_fixed_small"},
		{"Slot05_Size2", "int_silentrunning_mkii_size2_class3"},
	} {
		f := fitted(m.slot, m.code, plain())
		if !f.InTable {
			t.Fatalf("the module table does not hold %s; the test needs it", m.code)
		}
		v.Loadout.Modules = append(v.Loadout.Modules, f)
		slots[f.Module.Group] = m.slot
	}
	for _, g := range unknownEngineeringKinds(t) {
		if slots[g] == "" {
			t.Fatalf("no module of the %s is fitted; the test needs one of every kind on gamedata's list", g)
		}
	}
	return v, slots
}

// checkUnknownEngineeringText checks the refusal of a plan entry of a kind
// whose engineering is not known. The blueprint of every entry is one no
// table holds, so a refusal about it would show the check made after the
// blueprint is looked up.
func checkUnknownEngineeringText(t *testing.T, text, entry string, g gamedata.ModuleGroup) {
	t.Helper()
	for _, want := range []string{entry + ": " + unknownEngineeringWords(t, g), "Call again without this entry."} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}
	checkNotSaid(t, "the error", text, append([]string{"No Such Blueprint", "takes no blueprint", "single blueprint"}, saysNobodyWorksOnIt...))
}

// TestPlanRefusesAKindOfUnknownEngineering checks that a plan entry of a
// kind of module whose engineering is not known is refused with the one
// sentence about it, whether module_kind names the kind or fitted_module a
// fitted module of it, in engineering_plan and in material_trade's plan,
// before its blueprint is looked up.
func TestPlanRefusesAKindOfUnknownEngineering(t *testing.T) {
	kinds := unknownEngineeringKinds(t)
	const madeUpBlueprint = "No Such Blueprint"

	t.Run("module_kind", func(t *testing.T) {
		for _, g := range kinds {
			text := errorTextOf(t, &fakeTracker{inputs: planInputsView()}, engineeringPlan, map[string]any{"entries": []any{
				map[string]any{"blueprint": madeUpBlueprint, "target_grade": 3, "module_kind": strings.ToLower(g.Name()), "label": "New"},
			}})
			checkUnknownEngineeringText(t, text, `Entry 1 ("New")`, g)
		}
	})

	t.Run("fitted_module", func(t *testing.T) {
		v, slots := unknownEngineeringFitted(t)
		for _, g := range kinds {
			for _, word := range []string{g.Name(), slots[g]} {
				text := errorTextOf(t, &fakeTracker{inputs: v}, engineeringPlan, map[string]any{"entries": []any{
					ep1Entry(),
					map[string]any{"blueprint": madeUpBlueprint, "target_grade": 3, "fitted_module": word},
				}})
				checkUnknownEngineeringText(t, text, "Entry 2", g)
			}
		}
	})

	t.Run("material_trade", func(t *testing.T) {
		v, _ := unknownEngineeringFitted(t)
		v.Materials.Held = tradeHoldings()
		for _, g := range kinds {
			for _, entry := range []map[string]any{
				{"blueprint": madeUpBlueprint, "target_grade": 3, "module_kind": g.Name()},
				{"blueprint": madeUpBlueprint, "target_grade": 3, "fitted_module": g.Name()},
			} {
				text := errorTextOf(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), entry))
				checkUnknownEngineeringText(t, text, "Entry 1", g)
			}
		}
	})
}

// TestTextsNameTheKindsOfUnknownEngineering checks that the descriptions of
// engineers and engineering_plan each say, in one sentence, that the
// server's tables hold no engineer and no blueprint for some kinds the game
// has added and that it does not know whether they can be engineered, what
// the tool does with one, and name every kind gamedata lists, each with the
// update that added it.
func TestTextsNameTheKindsOfUnknownEngineering(t *testing.T) {
	kinds := unknownEngineeringKinds(t)
	cs, _ := connect(t, &fakeTracker{})
	for name, refused := range map[string]string{
		engineers:       "so offers refuses them: ",
		engineeringPlan: "so an entry on one is refused, by module_kind or by fitted_module: ",
	} {
		d := listedTool(t, cs, name).Description
		lead := "The server's tables hold no engineer and no blueprint for some kinds of module the game has added, " +
			"and it does not know whether they can be engineered, " + refused
		start := strings.Index(d, lead)
		if start < 0 {
			t.Errorf("%s lacks %q: %s", name, lead, d)
			continue
		}
		// The one sentence runs to the first full stop after its lead.
		end := strings.Index(d[start:], ". ")
		if end < 0 {
			t.Fatalf("%s: the sentence never ends: %s", name, d[start:])
		}
		sentence := d[start : start+end+1]
		for _, g := range kinds {
			update, _ := gamedata.EngineeringNotKnown(g)
			if !strings.Contains(sentence, "the "+g.Name()) {
				t.Errorf("%s: the sentence does not name the %s: %s", name, g.Name(), sentence)
			}
			if !strings.Contains(sentence, "added in the game's update "+update) {
				t.Errorf("%s: the sentence does not name the update %s that added the %s: %s", name, update, g.Name(), sentence)
			}
		}
	}
}
