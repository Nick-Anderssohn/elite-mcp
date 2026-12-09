package statetools_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/Nick-Anderssohn/elite-mcp/internal/commander"
	"github.com/Nick-Anderssohn/elite-mcp/internal/gamedata"
)

// killWarrantScanner is the kind of module the game removed in its update
// 4.5.0.0, as gamedata keys it.
const killWarrantScanner gamedata.ModuleGroup = "kill_warrant_scanner"

// juriIshmaak is an engineer whose offer on the Kill Warrant Scanner the
// table holds in doubt.
const juriIshmaak commander.EngineerID = 300250

// removalOfTheScanner is the sentence every refusal of the Kill Warrant
// Scanner holds.
const removalOfTheScanner = "The game removed the Kill Warrant Scanner in its update 4.5.0.0."

// requireRemoved fails the test unless gamedata gives the Kill Warrant
// Scanner as removed, so that each test below tests what it says.
func requireRemoved(t *testing.T) {
	t.Helper()
	if update, ok := gamedata.RemovedIn(killWarrantScanner); !ok || update != "4.5.0.0" {
		t.Fatalf("gamedata.RemovedIn(%q) = %q, %v; the test needs the scanner removed in 4.5.0.0", killWarrantScanner, update, ok)
	}
}

// offerGroupsOf returns the module_group of every offer of a full row.
func offerGroupsOf(t *testing.T, row map[string]any) []any {
	t.Helper()
	return fieldsOf(offersOf(t, row), "module_group")
}

// TestEngineersAndARemovedKind checks that engineers lists no kind of module
// the game has removed among what a named engineer works on, warns of no
// pair of that kind, and refuses it in offers with the removal.
func TestEngineersAndARemovedKind(t *testing.T) {
	requireRemoved(t)
	who := gamedata.OffersFor(killWarrantScanner)
	if len(who) == 0 {
		t.Fatal("no engineer works on the Kill Warrant Scanner in the table; the test needs the rows kept")
	}

	t.Run("not_listed", func(t *testing.T) {
		for start := 0; start < len(who); start += commander.MaxNamedEngineers {
			var names []any
			for _, o := range who[start:min(start+commander.MaxNamedEngineers, len(who))] {
				e, _ := gamedata.EngineerByID(o.EngineerID)
				names = append(names, e.Name)
			}
			_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": names})
			rows := rowsOf(t, got, "engineers")
			if len(rows) != len(names) {
				t.Fatalf("names %v gave %d rows, want one each", names, len(rows))
			}
			for _, row := range rows {
				groups := offerGroupsOf(t, row)
				if slices.Contains(groups, "Kill Warrant Scanner") {
					t.Errorf("%v works on %v, which lists the removed Kill Warrant Scanner", row["name"], groups)
				}
				if len(groups) == 0 {
					t.Errorf("%v works on nothing; only the removed kind is to be left out", row["name"])
				}
			}
		}
	})

	t.Run("offers_refused", func(t *testing.T) {
		for _, word := range []string{"kill warrant scanner", "Kill Warrant Scanners", "killwarrantscanner"} {
			fake := &fakeTracker{engineers: engineersView()}
			text := errorTextOf(t, fake, engineers, map[string]any{"offers": word})
			for _, want := range []string{removalOfTheScanner, "No engineer works on it now.", "without offers to see every engineer"} {
				if !strings.Contains(text, want) {
					t.Errorf("offers %q: the error lacks %q: %s", word, want, text)
				}
			}
			// A removed kind is not an unknown kind: no closest names.
			for _, not := range []string{"kind of module is named", "closest"} {
				if strings.Contains(text, not) {
					t.Errorf("offers %q: the error says %q, as of an unknown kind: %s", word, not, text)
				}
			}
			if fake.calls != 0 {
				t.Errorf("offers %q: the tracker was asked %d times, want none", word, fake.calls)
			}
		}
		// A word that names several kinds, the scanner among them, is
		// refused as before, with every kind it names.
		text := errorTextOf(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"offers": "scanner"})
		if !strings.Contains(text, "names more than one kind of module") || strings.Contains(text, removalOfTheScanner) {
			t.Errorf("offers \"scanner\" = %s, want the refusal of a word that names several kinds", text)
		}
	})

	t.Run("no_warning_for_its_pair", func(t *testing.T) {
		doubt := slices.ContainsFunc(gamedata.OffersOf(juriIshmaak), func(o gamedata.EngineerOffer) bool {
			return o.Group == killWarrantScanner && o.Unsure != ""
		})
		if !doubt {
			t.Fatal("the table holds Juri Ishmaak's offer on the Kill Warrant Scanner in no doubt; the test needs a pair in doubt")
		}
		e, _ := gamedata.EngineerByID(juriIshmaak)
		_, got := answerTo(t, &fakeTracker{engineers: engineersView()}, engineers, map[string]any{"names": []any{e.Name}})
		for _, w := range warningsOf(t, got) {
			if strings.Contains(w, "Kill Warrant Scanner") {
				t.Errorf("a warning names the removed kind: %s", w)
			}
		}
		if groups := offerGroupsOf(t, rowsOf(t, got, "engineers")[0]); slices.Contains(groups, "Kill Warrant Scanner") {
			t.Errorf("Juri Ishmaak works on %v, which lists the removed kind", groups)
		}
	})
}

// scannerFitted is planInputsView with a Kill Warrant Scanner fitted.
func scannerFitted() commander.EngineeringInputsView {
	v := planInputsView()
	v.Loadout.Modules = append(v.Loadout.Modules, fitted("TinyHardpoint1", "hpt_crimescanner_size0_class2", plain()))
	return v
}

// checkRemovalText checks the refusal of a plan entry of the removed kind.
// The blueprint of every entry is one no table holds, so a refusal about it
// would show the check made after the blueprint is looked up.
func checkRemovalText(t *testing.T, text, entry string) {
	t.Helper()
	for _, want := range []string{entry + ": " + removalOfTheScanner, "cannot be engineered", "without this entry"} {
		if !strings.Contains(text, want) {
			t.Errorf("the error lacks %q: %s", want, text)
		}
	}
	for _, not := range []string{"blueprint", "kind of module is named", "closest"} {
		if strings.Contains(text, not) {
			t.Errorf("the error says %q: %s", not, text)
		}
	}
}

// TestPlanRefusesARemovedKind checks that a plan entry whose kind of module
// the game has removed is refused with the removal, whether module_kind names
// the kind or fitted_module a fitted module of it, in engineering_plan and in
// material_trade's plan, before its blueprint is looked up.
func TestPlanRefusesARemovedKind(t *testing.T) {
	requireRemoved(t)
	const madeUpBlueprint = "No Such Blueprint"

	t.Run("module_kind", func(t *testing.T) {
		text := errorTextOf(t, &fakeTracker{inputs: planInputsView()}, engineeringPlan, map[string]any{"entries": []any{
			map[string]any{"blueprint": madeUpBlueprint, "target_grade": 3, "module_kind": "kill warrant scanner", "label": "Scanner"},
		}})
		checkRemovalText(t, text, `Entry 1 ("Scanner")`)
	})

	t.Run("fitted_module", func(t *testing.T) {
		for _, word := range []string{"kill warrant scanner", "TinyHardpoint1"} {
			text := errorTextOf(t, &fakeTracker{inputs: scannerFitted()}, engineeringPlan, map[string]any{"entries": []any{
				ep1Entry(),
				map[string]any{"blueprint": madeUpBlueprint, "target_grade": 3, "fitted_module": word},
			}})
			checkRemovalText(t, text, "Entry 2")
		}
	})

	t.Run("material_trade", func(t *testing.T) {
		v := scannerFitted()
		v.Materials.Held = tradeHoldings()
		for _, entry := range []map[string]any{
			{"blueprint": madeUpBlueprint, "target_grade": 3, "module_kind": "kill warrant scanner"},
			{"blueprint": madeUpBlueprint, "target_grade": 3, "fitted_module": "kill warrant scanner"},
		} {
			text := errorTextOf(t, &fakeTracker{inputs: v}, materialTrade, withPlan(tr1Args(), entry))
			checkRemovalText(t, text, "Entry 1")
		}
	})
}

// TestTextsNameTheRemovedKinds checks that the descriptions of engineers and
// engineering_plan say that a removed kind of module is not offered, and
// name every kind gamedata lists as removed, with its update.
func TestTextsNameTheRemovedKinds(t *testing.T) {
	removed := gamedata.RemovedKinds()
	if len(removed) == 0 {
		t.Fatal("gamedata lists no removed kind; the test needs one")
	}
	cs, _ := connect(t, &fakeTracker{})
	for _, name := range []string{engineers, engineeringPlan} {
		d := listedTool(t, cs, name).Description
		if !strings.Contains(d, "A kind of module the game has removed is not offered") {
			t.Errorf("%s does not say a removed kind is not offered: %s", name, d)
		}
		for _, g := range removed {
			update, _ := gamedata.RemovedIn(g)
			if want := "the " + g.Name() + ", removed in the game's update " + update; !strings.Contains(d, want) {
				t.Errorf("%s lacks %q: %s", name, want, d)
			}
		}
	}
}
